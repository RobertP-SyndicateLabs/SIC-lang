package compiler

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// The research journal preserves an equal-size record for each logical slot,
// including silent decisions. Silence has no payload or external authority.
const ConvergenceSlotBytes = 24576
const ConvergenceChunkSlots = 128
const ConvergenceMaxSlots = 32768
const convergenceHeaderBytes = 64
const convergenceTextOffset = 40

type convergenceSlot struct {
	event   RenewalEvent
	visible bool
}

type convergenceBuffer struct {
	pending           []convergenceSlot
	retired, accepted int
}

func newConvergenceBuffer(capacity int) convergenceBuffer {
	return convergenceBuffer{pending: make([]convergenceSlot, 0, capacity)}
}
func (b *convergenceBuffer) reserve(s convergenceSlot) bool {
	if len(b.pending) == cap(b.pending) {
		return false
	}
	b.pending = append(b.pending, s)
	b.accepted++
	return true
}
func (b *convergenceBuffer) retire(n int) {
	if n < 0 || n > len(b.pending) {
		panic("invalid logical retirement")
	}
	copy(b.pending, b.pending[n:])
	clear(b.pending[len(b.pending)-n:])
	b.pending = b.pending[:len(b.pending)-n]
	b.retired += n
}

type ConvergenceReceipt struct {
	Kind          string     `json:"kind"`
	Sequence      int        `json:"sequence"`
	Generation    uint64     `json:"generation"`
	Claim         string     `json:"claim"`
	Text          *string    `json:"text,omitempty"`
	Accepted      time.Time  `json:"accepted"`
	Claimed       time.Time  `json:"claimed"`
	Deadline      *time.Time `json:"deadline"`
	GapStart      int        `json:"gap_start,omitempty"`
	MissedVisible int        `json:"missed_visible,omitempty"`
	SilentSlots   int        `json:"silent_slots,omitempty"`
}
type ConvergenceTailEntry struct {
	Sequence int  `json:"sequence"`
	Visible  bool `json:"visible"`
	RenewalEvent
}
type ConvergenceReport struct {
	Kind           string                 `json:"kind"`
	Steps          int                    `json:"steps"`
	Generations    uint64                 `json:"generations"`
	AcceptedSlots  int                    `json:"accepted_slots"`
	CommittedSlots int                    `json:"committed_slots"`
	VisibleEvents  int                    `json:"visible_events"`
	Chunks         int                    `json:"chunks"`
	HeadSHA256     string                 `json:"head_sha256"`
	Status         string                 `json:"journal_status"`
	Tail           []ConvergenceTailEntry `json:"untransferred_slot_audit"`
	TailSlots      int                    `json:"untransferred_slots"`
}

// Host-owned private directory. Fixed-size byte transfers have no
// observation-dependent length, but real filesystem timing/failure does not
// have an observation-independent scheduling guarantee.
type convergenceJournal struct {
	directory string
	chunks    int
	head      [32]byte
	failure   error
	// deterministic test-only failure, keyed by next chunk ordinal
	failAt int
}

func (j *convergenceJournal) transfer(b *convergenceBuffer, n int) error {
	if j.failure != nil {
		return j.failure
	}
	if n == 0 {
		return nil
	}
	if n < 0 || n > len(b.pending) {
		return fmt.Errorf("invalid transfer extent")
	}
	if j.failAt == j.chunks+1 {
		j.failure = errors.New("simulated scheduled journal failure")
		return j.failure
	}
	err := j.write(b, n)
	if err != nil {
		j.failure = err
		return err
	}
	b.retire(n)
	j.chunks++
	return nil
}
func (j *convergenceJournal) write(b *convergenceBuffer, n int) error {
	final := filepath.Join(j.directory, fmt.Sprintf("slots-%06d.bin", j.chunks+1))
	temp := final + ".pending"
	if _, err := os.Lstat(final); !os.IsNotExist(err) {
		return fmt.Errorf("journal destination unexpectedly present or inaccessible")
	}
	f, err := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	owned := true
	defer func() {
		if owned {
			_ = os.Remove(temp)
		}
	}()
	h := sha256.New()
	writer := io.MultiWriter(f, h)
	header := make([]byte, convergenceHeaderBytes)
	copy(header, []byte("SICCV001"))
	binary.BigEndian.PutUint64(header[8:], uint64(j.chunks+1))
	binary.BigEndian.PutUint64(header[16:], uint64(b.retired+1))
	binary.BigEndian.PutUint32(header[24:], uint32(n))
	copy(header[32:], j.head[:])
	_, err = writer.Write(header)
	buf := make([]byte, ConvergenceSlotBytes)
	for i := 0; i < n && err == nil; i++ {
		err = encodeConvergenceSlot(buf, b.pending[i], b.retired+i+1)
		if err == nil {
			_, err = writer.Write(buf)
		}
	}
	closeErr := f.Close()
	if err = errors.Join(err, closeErr); err != nil {
		return err
	}
	if err = os.Rename(temp, final); err != nil {
		return err
	}
	owned = false
	copy(j.head[:], h.Sum(nil))
	return nil
}
func encodeConvergenceSlot(dst []byte, slot convergenceSlot, sequence int) error {
	clear(dst)
	if len(dst) != ConvergenceSlotBytes {
		return errors.New("invalid fixed slot buffer")
	}
	e := slot.event
	if len(e.Text) > renewalMaxEventBytes || len(e.Text) > len(dst)-convergenceTextOffset {
		return errors.New("slot payload too wide")
	}
	binary.BigEndian.PutUint64(dst, uint64(sequence))
	binary.BigEndian.PutUint64(dst[8:], e.Generation)
	binary.BigEndian.PutUint64(dst[16:], uint64(e.Accepted.UnixNano()))
	if e.Deadline != nil {
		dst[32] = 1
		binary.BigEndian.PutUint64(dst[24:], uint64(e.Deadline.UnixNano()))
	}
	if slot.visible {
		dst[33] = 1
		binary.BigEndian.PutUint32(dst[36:], uint32(len(e.Text)))
		copy(dst[convergenceTextOffset:], e.Text)
	}
	return nil
}

// The producer owns slots and retirement. Claims never replenish quota or
// retire occupied capacity, and arbitrary stdout is never called by producer.
type ConvergenceSession struct {
	mu                              sync.Mutex
	ctx                             context.Context
	changed, done                   chan struct{}
	buffer                          convergenceBuffer
	finalPending                    []convergenceSlot // unread committed terminal slots only
	finalBase                       int               // absolute index of first retained terminal slot
	journal                         convergenceJournal
	quota                           int
	generation                      uint64
	cursor, visible                 int
	gapStart, gapVisible, gapSilent int
	completed                       bool
	result                          ConvergenceReport
	err                             error
}

func StartRenewalConvergence(ctx context.Context, source, name, directory string, quota int) *ConvergenceSession {
	return startRenewalConvergence(ctx, source, name, directory, quota, ConvergenceChunkSlots, observationAuthorization{provider: observationProvider{filesystem: os.DirFS("/")}, provenance: "MEASURED", maximumAge: observationMaximumAge}, canonicalMaxSteps, nil, 0)
}
func startRenewalConvergence(ctx context.Context, source, name, directory string, quota, capacity int, auth observationAuthorization, limit int, hook func(uint64), failAt int) *ConvergenceSession {
	if ctx == nil {
		ctx = context.Background()
	}
	s := &ConvergenceSession{ctx: ctx, changed: make(chan struct{}), done: make(chan struct{}), quota: quota, journal: convergenceJournal{directory: directory, failAt: failAt}}
	if capacity > 0 && capacity <= ConvergenceChunkSlots {
		s.buffer = newConvergenceBuffer(capacity)
	}
	go func() {
		r, err := executeRenewalConvergence(ctx, source, name, auth, limit, hook, s)
		s.mu.Lock()
		// A successful transfer retires all slots equally. Failed transfer leaves
		// bounded private tail; no retry. Scope validity is irrelevant to history.
		if s.journal.failure == nil && s.buffer.accepted > 0 {
			if x := s.finalTransferLocked(); x != nil {
				err = errors.Join(err, x)
			}
		}
		result := ConvergenceReport{Kind: "historical-simulated-slot-journal", Steps: r.Steps, Generations: r.Generations, AcceptedSlots: s.buffer.accepted, CommittedSlots: s.buffer.retired, VisibleEvents: s.visible, Chunks: s.journal.chunks, HeadSHA256: hex.EncodeToString(s.journal.head[:]), Status: "committed", Tail: []ConvergenceTailEntry{}, TailSlots: len(s.buffer.pending)}
		if s.journal.failure != nil {
			result.Status = "transfer-failed"
		} else if s.buffer.accepted == 0 {
			result.Status = "no-slots"
		}
		for i, x := range s.buffer.pending {
			result.Tail = append(result.Tail, ConvergenceTailEntry{s.buffer.retired + i + 1, x.visible, cloneConvergenceEvent(x.event)})
		}
		s.result, s.err, s.completed = result, err, true
		close(s.done)
		s.notify()
		s.mu.Unlock()
	}()
	return s
}
func cloneConvergenceEvent(e RenewalEvent) RenewalEvent {
	if e.Deadline != nil {
		d := *e.Deadline
		e.Deadline = &d
	}
	return e
}

// Final transfer commits history immediately without waiting for telemetry.
// Keep only the unread terminal chunk claimable, independent of journal
// retirement. Next still applies the same lifetime and generation predicates.
// Regular transfers (and their bounded gap) remain unchanged.
func (s *ConvergenceSession) finalTransferLocked() error {
	start := max(s.cursor, s.buffer.retired)
	unread := append([]convergenceSlot(nil), s.buffer.pending[start-s.buffer.retired:]...)
	if err := s.journal.transfer(&s.buffer, len(s.buffer.pending)); err != nil {
		return err
	}
	s.finalBase, s.finalPending = start, unread
	return nil
}

func (s *ConvergenceSession) claimSlot(pos int) convergenceSlot {
	if pos < s.buffer.retired {
		return s.finalPending[pos-s.finalBase]
	}
	return s.buffer.pending[pos-s.buffer.retired]
}

func (s *ConvergenceSession) advanceCursor(end int) {
	if s.cursor < s.buffer.retired {
		n := min(end, s.buffer.retired) - s.cursor
		clear(s.finalPending[:n])
		s.finalPending = s.finalPending[n:]
		s.finalBase += n
		if len(s.finalPending) == 0 {
			s.finalPending = nil
		}
	}
	s.cursor = end
}

// transferLocked advances telemetry cursor only after the historical prefix
// is committed. Unread retired-visible and deliberately silent slots are
// accounted separately in a single bounded metadata gap.
func (s *ConvergenceSession) transferLocked(n int) error {
	end := s.buffer.retired + n
	start := max(s.cursor, s.buffer.retired)
	var visible, silent int
	for pos := start; pos < end; pos++ {
		if s.buffer.pending[pos-s.buffer.retired].visible {
			visible++
		} else {
			silent++
		}
	}
	if err := s.journal.transfer(&s.buffer, n); err != nil {
		return err
	}
	if end > start {
		if s.gapStart == 0 {
			s.gapStart = start + 1
		}
		s.gapVisible += visible
		s.gapSilent += silent
		s.cursor = end
	}
	s.notify()
	return nil
}
func (s *ConvergenceSession) notify() { close(s.changed); s.changed = make(chan struct{}) }
func (s *ConvergenceSession) Wait() (ConvergenceReport, error) {
	<-s.done
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.result
	r.Tail = append([]ConvergenceTailEntry{}, r.Tail...)
	for i := range r.Tail {
		r.Tail[i].RenewalEvent = cloneConvergenceEvent(r.Tail[i].RenewalEvent)
	}
	return r, s.err
}

// Next claims a visible historical record if still retained. A retired slot
// is skipped independent of visibility; journal is the authoritative history.
// No guarantee every telemetry event is seen by a slow reader.
func (s *ConvergenceSession) Next(ctx context.Context) (ConvergenceReceipt, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	for {
		s.mu.Lock()
		if err := s.ctx.Err(); err != nil {
			s.mu.Unlock()
			return ConvergenceReceipt{}, err
		}
		if err := ctx.Err(); err != nil {
			s.mu.Unlock()
			return ConvergenceReceipt{}, err
		}
		if s.cursor < s.buffer.retired && (s.cursor != s.finalBase || len(s.finalPending) != s.buffer.retired-s.finalBase) {
			panic("unaccounted telemetry retirement")
		}
		if s.gapStart != 0 {
			r := ConvergenceReceipt{Kind: "historical-telemetry-gap", Sequence: s.cursor, GapStart: s.gapStart, MissedVisible: s.gapVisible, SilentSlots: s.gapSilent, Claim: "audit-not-alert", Claimed: time.Now()}
			if err := s.ctx.Err(); err != nil {
				s.mu.Unlock()
				return ConvergenceReceipt{}, err
			}
			if err := ctx.Err(); err != nil {
				s.mu.Unlock()
				return ConvergenceReceipt{}, err
			}
			s.gapStart, s.gapVisible, s.gapSilent = 0, 0, 0
			s.mu.Unlock()
			return r, nil
		}
		for s.cursor < s.buffer.accepted {
			x := s.claimSlot(s.cursor)
			if err := s.ctx.Err(); err != nil {
				s.mu.Unlock()
				return ConvergenceReceipt{}, err
			}
			if err := ctx.Err(); err != nil {
				s.mu.Unlock()
				return ConvergenceReceipt{}, err
			}
			if !x.visible {
				start := s.cursor + 1
				end := s.cursor
				for end < s.buffer.accepted && !s.claimSlot(end).visible {
					end++
				}
				r := ConvergenceReceipt{Kind: "historical-telemetry-gap", Sequence: end, GapStart: start, SilentSlots: end - start + 1, Claim: "audit-not-alert", Claimed: time.Now()}
				if err := s.ctx.Err(); err != nil {
					s.mu.Unlock()
					return ConvergenceReceipt{}, err
				}
				if err := ctx.Err(); err != nil {
					s.mu.Unlock()
					return ConvergenceReceipt{}, err
				}
				s.advanceCursor(end)
				s.mu.Unlock()
				return r, nil
			}
			e := cloneConvergenceEvent(x.event)
			now := time.Now()
			r := ConvergenceReceipt{Kind: "historical-simulated-telemetry", Sequence: s.cursor + 1, Generation: e.Generation, Accepted: e.Accepted, Claimed: now, Deadline: e.Deadline}
			switch {
			case e.Deadline == nil:
				r.Claim = "independent"
			case e.Generation != s.generation:
				r.Claim = "retired"
			case now.Before(e.Accepted) || now.After(*e.Deadline):
				r.Claim = "expired"
			default:
				r.Claim = "fresh-at-owned-claim"
			}
			if r.Claim == "independent" || r.Claim == "fresh-at-owned-claim" {
				t := e.Text
				r.Text = &t
			}
			if err := s.ctx.Err(); err != nil {
				s.mu.Unlock()
				return ConvergenceReceipt{}, err
			}
			if err := ctx.Err(); err != nil {
				s.mu.Unlock()
				return ConvergenceReceipt{}, err
			}
			s.advanceCursor(s.cursor + 1)
			s.mu.Unlock()
			return r, nil
		}
		if s.completed {
			s.mu.Unlock()
			return ConvergenceReceipt{}, io.EOF
		}
		changed := s.changed
		s.mu.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
		case <-s.ctx.Done():
		}
	}
}

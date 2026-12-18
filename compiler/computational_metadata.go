package compiler

import "time"

// observationMetadata is immutable associated information, not a provider,
// credential, binding permission, or computational payload. Nil means no
// observation dependency. A bounded summary retains the earliest deadline
// and latest acquisition start, plus the union of provenance classes.
type observationMetadata struct {
	origins uint8
	started time.Time
	expires time.Time
	invalid bool
}

const (
	metadataMeasured uint8 = 1 << iota
	metadataSimulated
)

func newObservationMetadata(provenance string, started time.Time, age time.Duration, measured bool) *observationMetadata {
	m := &observationMetadata{}
	switch provenance {
	case "MEASURED":
		m.origins = metadataMeasured
	case "SIMULATED":
		m.origins = metadataSimulated
	default:
		m.invalid = true
	}
	if measured {
		if started.IsZero() || age <= 0 {
			m.invalid = true
		} else {
			m.started = started
			m.expires = started.Add(age)
		}
	}
	return m
}

func combineObservationMetadata(a, b *observationMetadata) *observationMetadata {
	if a == nil {
		return b
	}
	if b == nil || a == b {
		return a
	}
	m := *a
	m.origins |= b.origins
	m.invalid = a.invalid || b.invalid
	if b.started.After(m.started) {
		m.started = b.started
	}
	if m.expires.IsZero() || (!b.expires.IsZero() && b.expires.Before(m.expires)) {
		m.expires = b.expires
	}
	if m == *a {
		return a
	}
	if m == *b {
		return b
	}
	return &m
}

// A zero deadline on valid metadata describes an observation identity
// query, not a measured sample. Expiry never renews through derivation.
func (m *observationMetadata) freshnessAt(now time.Time) error {
	if m == nil {
		return nil
	}
	if m.invalid || (!m.expires.IsZero() && (now.Before(m.started) || now.After(m.expires))) {
		return errObservationStale
	}
	return nil
}

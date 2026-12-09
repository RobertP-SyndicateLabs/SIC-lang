package compiler

import (
	"net/http"
	"time"
)

// These are provisional host-service defaults,
// not canonical language semantics.
const (
	altarDefaultAdmissionLimit = 32

	altarReadHeaderTimeout = 5 * time.Second
	altarReadTimeout       = 15 * time.Second
	altarWriteTimeout      = 30 * time.Second
	altarIdleTimeout       = 60 * time.Second

	altarMaxHeaderBytes = 64 << 10
)

// altarAdmission owns capacity for one activated
// service. It does not impose a global limit or
// redefine computational coordination capacity.
type altarAdmission struct {
	slots chan struct{}
	next  http.Handler
}

func newAltarAdmission(
	next http.Handler,
	limit int,
) *altarAdmission {
	if next == nil || limit <= 0 {
		panic("invalid ALTAR admission configuration")
	}

	return &altarAdmission{
		slots: make(chan struct{}, limit),
		next:  next,
	}
}

func (a *altarAdmission) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Context().Err() != nil {
		return
	}

	// No internal admission queue. Saturated
	// services reject rather than accumulate work.
	select {
	case a.slots <- struct{}{}:
		defer func() {
			<-a.slots
		}()

	default:
		http.Error(
			w,
			"service unavailable",
			http.StatusServiceUnavailable,
		)
		return
	}

	// Cancellation may have occurred while
	// admission was being established.
	if r.Context().Err() != nil {
		return
	}

	// Capacity remains occupied until the actual
	// handler returns, including panic unwinding.
	//
	// Cancellation alone does not imply that
	// computational execution has terminated.
	a.next.ServeHTTP(w, r)
}

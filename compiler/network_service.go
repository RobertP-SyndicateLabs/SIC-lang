package compiler

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
)

type altarServer struct {
	registrationMu sync.Mutex
	routeRegistry  *altarRouteRegistry
	stopping       bool
	addr           string
	mux            *http.ServeMux
	registered     map[string]bool
	started        bool

	seal string // if non-empty, ALTAR is sealed and requires matching SEAL to modify

	lifecycleMu sync.Mutex
	listener    net.Listener
	server      *http.Server
	terminated  chan struct{}
	serveErr    error
}

// activate binds synchronously before recording
// successful service activation.
//
// The configured address is preserved separately
// from the actual bound address.
func (s *altarServer) activate() error {
	return s.activateWithPublication(nil)
}

// Publication runs under the lifecycle lock.
// It must not call lifecycle methods recursively.
//
// A fresh bind is established before publication,
// but Serve is not launched until publication completes.
func (s *altarServer) activateWithPublication(
	publish func(),
) error {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()

	if s.stopping {
		return fmt.Errorf(
			"ALTAR: service shutdown in progress",
		)
	}

	if s.started {
		if publish != nil {
			publish()
		}
		return nil
	}

	if s.mux == nil {
		return fmt.Errorf("ALTAR: missing service handler")
	}

	if s.server != nil {
		return fmt.Errorf(
			"ALTAR: previous service requires shutdown",
		)
	}

	listener, err := net.Listen("tcp", s.addr)

	if err != nil {
		return err
	}

	server := &http.Server{
		Handler: newAltarAdmission(
			s.mux, altarDefaultAdmissionLimit,
		),
		ReadHeaderTimeout: altarReadHeaderTimeout,
		ReadTimeout:       altarReadTimeout,
		WriteTimeout:      altarWriteTimeout,
		IdleTimeout:       altarIdleTimeout,
		MaxHeaderBytes:    altarMaxHeaderBytes,
	}

	done := make(chan struct{})

	s.listener = listener
	s.server = server
	s.terminated = done
	s.serveErr = nil
	s.started = true

	if publish != nil {
		publish()
	}

	go func() {
		err := server.Serve(listener)

		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}

		s.lifecycleMu.Lock()
		s.serveErr = err
		s.started = false
		close(done)
		s.lifecycleMu.Unlock()
	}()

	return nil
}

// boundAddress reports the actual listener address,
// including an automatically allocated port.
func (s *altarServer) boundAddress() string {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()

	if s.listener == nil || !s.started {
		return ""
	}

	return s.listener.Addr().String()
}

// shutdown terminates the owned service explicitly.
// A context deadline bounds graceful shutdown.
//
// A failed graceful shutdown retains the service
// handles so shutdown can be attempted again.
func (s *altarServer) shutdown(
	ctx context.Context,
) error {
	s.lifecycleMu.Lock()

	server := s.server
	listener := s.listener
	done := s.terminated

	if server != nil {
		s.stopping = true
	}

	s.lifecycleMu.Unlock()

	if server == nil {
		return nil
	}

	// Shutdown marks the server as shutting down.
	// Closing the listener also covers activation
	// immediately followed by shutdown, before Serve
	// has registered its listener.
	err := server.Shutdown(ctx)

	if err != nil {
		return err
	}

	if listener != nil {
		_ = listener.Close()
	}

	select {
	case <-done:
	case <-ctx.Done():
		return ctx.Err()
	}

	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()

	if s.server == server {
		err = s.serveErr
		s.server = nil
		s.listener = nil
		s.terminated = nil
		s.started = false
		s.stopping = false
	}

	return err
}

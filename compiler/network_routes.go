package compiler

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync/atomic"
)

// altarRoute is a private staged route declaration.
type altarRoute struct {
	method  string
	path    string
	handler http.HandlerFunc
}

// altarRouteRegistry preserves a stable HTTP entry
// point while dispatch generations remain immutable.
//
// Route collection updates are serialized by the
// owning service. Requests only load current.
type altarRouteRegistry struct {
	routes  []altarRoute
	current atomic.Pointer[http.ServeMux]
}

func (r *altarRouteRegistry) ServeHTTP(
	w http.ResponseWriter,
	req *http.Request,
) {
	mux := r.current.Load()

	if mux == nil {
		http.NotFound(w, req)
		return
	}

	mux.ServeHTTP(w, req)
}

// Recover only around pattern registration.
// Computational handler execution is outside
// this recovery boundary.
func altarRegisterPattern(
	mux *http.ServeMux,
	pattern string,
	handler http.Handler,
) (err error) {
	defer func() {
		if failure := recover(); failure != nil {
			err = fmt.Errorf(
				"ALTAR: invalid or conflicting route pattern %q: %v",
				pattern, failure,
			)
		}
	}()

	mux.Handle(pattern, handler)
	return nil
}

// buildAltarDispatch constructs an independent
// candidate without altering a published table.
//
// Path matching retains the existing ServeMux model.
// Method selection is explicit within each path.
func buildAltarDispatch(
	routes []altarRoute,
) (*http.ServeMux, map[string]bool, error) {
	mux := http.NewServeMux()
	identities := make(map[string]bool)

	byPath := make(
		map[string]map[string]http.HandlerFunc,
	)

	var paths []string

	for _, route := range routes {
		switch route.method {
		case "GET", "POST", "PUT", "DELETE":
		default:
			return nil, nil, fmt.Errorf(
				"ALTAR: unsupported method %q",
				route.method,
			)
		}

		if !strings.HasPrefix(route.path, "/") ||
			strings.ContainsAny(route.path, " \t\r\n") ||
			route.handler == nil {
			return nil, nil, fmt.Errorf(
				"ALTAR: invalid route path %q",
				route.path,
			)
		}

		identity := route.method + " " + route.path

		if identities[identity] {
			return nil, nil, fmt.Errorf(
				"ALTAR: duplicate route %s",
				identity,
			)
		}

		identities[identity] = true

		methods := byPath[route.path]

		if methods == nil {
			methods = make(
				map[string]http.HandlerFunc,
			)
			byPath[route.path] = methods
			paths = append(paths, route.path)
		}

		methods[route.method] = route.handler
	}

	for _, path := range paths {
		methods := byPath[path]

		allowed := make([]string, 0, len(methods))

		for method := range methods {
			allowed = append(allowed, method)
		}

		sort.Strings(allowed)
		allow := strings.Join(allowed, ", ")

		handler := http.HandlerFunc(
			func(w http.ResponseWriter, req *http.Request) {
				selected := methods[req.Method]

				if selected == nil {
					w.Header().Set("Allow", allow)

					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
					return
				}

				selected(w, req)
			},
		)

		if err := altarRegisterPattern(
			mux, path, handler,
		); err != nil {
			return nil, nil, err
		}
	}

	return mux, identities, nil
}

// publishAltarRoutes validates the complete
// candidate before committing any new routes.
//
// Registration is service-local and serialized.
// Binding succeeds before publication, and a
// newly bound listener serves only afterward.
func (s *altarServer) publishAltarRoutes(
	additions []altarRoute,
) error {
	s.registrationMu.Lock()
	defer s.registrationMu.Unlock()

	registry := s.routeRegistry

	if registry == nil {
		if len(s.registered) != 0 {
			return fmt.Errorf(
				"ALTAR: unmanaged registrations cannot be replaced",
			)
		}

		if s.mux == nil {
			return fmt.Errorf(
				"ALTAR: missing service handler",
			)
		}

		registry = &altarRouteRegistry{}
	}

	candidate := make(
		[]altarRoute,
		0,
		len(registry.routes)+len(additions),
	)

	candidate = append(candidate, registry.routes...)
	candidate = append(candidate, additions...)

	mux, identities, err := buildAltarDispatch(candidate)

	if err != nil {
		return err
	}

	// Keep the existing outer mux stable for legacy
	// registration-only fixtures and callers.
	//
	// Installing an empty wrapper does not publish
	// any candidate route. A failed bind can leave
	// this internal wrapper available for retry.
	if s.routeRegistry == nil {
		if err := altarRegisterPattern(
			s.mux, "/", registry,
		); err != nil {
			return err
		}

		s.routeRegistry = registry
	}

	err = s.activateWithPublication(func() {
		registry.routes = candidate
		s.registered = identities
		registry.current.Store(mux)
	})

	if err != nil {
		return fmt.Errorf(
			"ALTAR: service activation failed: %w",
			err,
		)
	}

	return nil
}

package rest

import (
	"net/http"
	"slices"
	"strings"
)

type Middleware = func(http.Handler) http.Handler

type Mux struct {
	mux         *http.ServeMux
	middlewares []Middleware
	actions     map[string]map[string]http.Handler
}

func NewMux() *Mux {
	return &Mux{
		mux:         http.NewServeMux(),
		middlewares: make([]Middleware, 0),
		actions:     make(map[string]map[string]http.Handler),
	}
}

func (m *Mux) RegisterMiddleware(mw Middleware) {
	m.middlewares = append(m.middlewares, mw)
}

func (m *Mux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	var chain http.Handler = http.HandlerFunc(handler)

	for _, mw := range slices.Backward(m.middlewares) {
		chain = mw(chain)
	}

	resourcePattern, action, isAction := strings.Cut(pattern, "}:")
	if !isAction {
		m.mux.Handle(pattern, chain)
		return
	}

	resourcePattern += "}"
	resourceName := resourcePattern[strings.LastIndex(resourcePattern, "{")+1 : len(resourcePattern)-1]
	actions, registered := m.actions[resourcePattern]
	if !registered {
		actions = make(map[string]http.Handler)
		m.actions[resourcePattern] = actions
		m.mux.HandleFunc(resourcePattern, func(w http.ResponseWriter, r *http.Request) {
			resourceID, action, _ := strings.Cut(r.PathValue(resourceName), ":")
			handler, found := actions[action]
			if !found {
				http.NotFound(w, r)
				return
			}

			r.SetPathValue(resourceName, resourceID)
			handler.ServeHTTP(w, r)
		})
	}

	if _, registered := actions[action]; registered {
		panic("duplicate action pattern: " + pattern)
	}

	actions[action] = chain
}

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mux.ServeHTTP(w, r)
}

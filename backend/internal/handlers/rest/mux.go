package rest

import (
	"net/http"
	"net/url"
	"slices"

	"github.com/go-chi/chi/v5"
)

type Middleware = func(http.Handler) http.Handler

type Mux struct {
	mux         *chi.Mux
	middlewares []Middleware
}

func NewMux() *Mux {
	return &Mux{
		mux:         chi.NewRouter(),
		middlewares: make([]Middleware, 0),
	}
}

func (m *Mux) RegisterMiddleware(mw Middleware) {
	m.middlewares = append(m.middlewares, mw)
}

func (m *Mux) HandleFunc(method, path string, handler func(http.ResponseWriter, *http.Request)) {
	var chain http.Handler = http.HandlerFunc(handler)

	for _, mw := range slices.Backward(m.middlewares) {
		chain = mw(chain)
	}

	m.mux.Method(method, path, unescapePathValues(chain))
}

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mux.ServeHTTP(w, r)
}

func unescapePathValues(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawPath != "" {
			for _, key := range chi.RouteContext(r.Context()).URLParams.Keys {
				value, err := url.PathUnescape(r.PathValue(key))
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				r.SetPathValue(key, value)
			}
		}
		next.ServeHTTP(w, r)
	})
}

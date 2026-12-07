package rest

import (
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Middleware = func(http.Handler) http.Handler

type Mux struct {
	mux         *chi.Mux
	middlewares []Middleware
}

func NewMux() *Mux {
	mux := chi.NewRouter()
	mux.Use(middleware.GetHead)

	return &Mux{
		mux:         mux,
		middlewares: make([]Middleware, 0),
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

	method, path, hasMethod := strings.Cut(pattern, " ")
	if !hasMethod {
		path = pattern
	}
	if strings.HasSuffix(path, "/") {
		path += "*"
	}

	chain = unescapePathValues(chain)
	if hasMethod {
		m.mux.Method(method, path, chain)
	} else {
		m.mux.Handle(path, chain)
	}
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

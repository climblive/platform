package rest

import (
	"net"
	"net/http"
	"net/url"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/go-errors/errors"
)

func RequestSecurity(origin string) (Middleware, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" ||
		u.Fragment != "" ||
		u.Path != "" ||
		u.Opaque != "" {
		return nil, errors.Wrap(domain.ErrInvalidData, 0)
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "host.docker.internal"
	if ip := net.ParseIP(u.Hostname()); ip != nil {
		local = ip.IsLoopback()
	}
	if u.Scheme != "https" && (u.Scheme != "http" || !local) {
		return nil, errors.Wrap(domain.ErrInvalidData, 0)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			unsafe := true
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				unsafe = false
			}
			cookieName, _ := sessions.CookieScope(r.Context())
			if unsafe || len(r.CookiesNamed(cookieName)) > 0 {
				fetchSite := r.Header.Get("Sec-Fetch-Site")
				origins := r.Header.Values("Origin")
				validOrigin := len(origins) == 1 && origins[0] == origin
				if len(origins) == 0 && !unsafe && fetchSite == "same-origin" {
					validOrigin = true
				}
				if !validOrigin || (fetchSite != "" && fetchSite != "same-origin") {
					w.WriteHeader(http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}, nil
}

package rest

import (
	"context"
	"net/http"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/go-errors/errors"
)

type sessionService interface {
	Resolve(ctx context.Context, secret string) (domain.Session, domain.Identity, bool, error)
	Logout(ctx context.Context, secret string) error
	Anonymous(ctx context.Context, previousSecret string) (domain.Session, domain.Identity, string, error)
}

func InstallSessionHandler(mux *Mux, service sessionService) {
	mux.HandleFunc(http.MethodPost, "/auth/anonymous", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		previous, err := sessions.ReadCookie(r)
		if err != nil || r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		session, identity, secret, err := service.Anonymous(r.Context(), previous)
		if err != nil {
			handleError(w, err)
			return
		}
		sessions.SetCookie(r.Context(), w, secret, session.ExpiresAt)
		writeResponse(w, http.StatusOK, identity)
	})
	mux.HandleFunc(http.MethodGet, "/auth/identity", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		secret, err := sessions.ReadCookie(r)
		if err != nil || secret == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		session, identity, renewed, err := service.Resolve(r.Context(), secret)
		if errors.Is(err, domain.ErrNotAuthenticated) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if err != nil {
			handleError(w, err)
			return
		}
		if renewed {
			sessions.SetCookie(r.Context(), w, secret, session.ExpiresAt)
		}
		writeResponse(w, http.StatusOK, identity)
	})
	mux.HandleFunc(http.MethodPost, "/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		secret, err := sessions.ReadCookie(r)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if err := service.Logout(r.Context(), secret); err != nil {
			handleError(w, err)
			return
		}
		sessions.ClearCookie(r.Context(), w)
		writeResponse(w, http.StatusNoContent, nil)
	})
}

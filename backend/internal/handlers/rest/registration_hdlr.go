package rest

import (
	"context"
	"net/http"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
)

type registrationUseCase interface {
	Issue(context.Context, domain.CompetitionID) (domain.SignedToken, error)
	Stream(context.Context, domain.CompetitionID, func(domain.SignedToken) error) error
	Exchange(context.Context, string, string) (domain.RegistrationConfirmation, domain.Session, string, error)
	Complete(context.Context, string, domain.CompetitorRegistrationRequest) (domain.Competitor, error)
}

func InstallRegistrationHandler(mux *Mux, uc registrationUseCase) {
	mux.HandleFunc(http.MethodGet, "/competitions/{id}/registration/stream", registrationStream(uc))
	mux.HandleFunc(http.MethodPost, "/competitions/{id}/registration", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseCompetitionID(r.PathValue("id"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		grant, err := uc.Issue(r.Context(), id)
		if err != nil {
			handleError(w, err)
			return
		}
		writeResponse(w, http.StatusOK, grant)
	})
	mux.HandleFunc(http.MethodPost, "/registration/exchange", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Token string `json:"token"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		previous, err := sessions.ReadCookie(r)
		if err != nil || r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		confirmation, session, secret, err := uc.Exchange(r.Context(), body.Token, previous)
		if err != nil {
			handleError(w, err)
			return
		}
		sessions.SetCookie(w, secret, session.ExpiresAt)
		writeResponse(w, http.StatusOK, confirmation)
	})
	mux.HandleFunc(http.MethodPost, "/registration/complete", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Token        string                               `json:"token"`
			Registration domain.CompetitorRegistrationRequest `json:"registration"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		competitor, err := uc.Complete(r.Context(), body.Token, body.Registration)
		if err != nil {
			handleError(w, err)
			return
		}
		writeResponse(w, http.StatusOK, competitor)
	})
}

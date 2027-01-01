package rest

import (
	"context"
	"net/http"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
)

type recoveryUseCase interface {
	Issue(context.Context, domain.CompetitorID) (domain.SignedToken, error)
	Exchange(context.Context, string, string) (domain.RecoveryConfirmation, domain.Session, string, error)
	Complete(context.Context, string, bool) (domain.Competitor, error)
	ListAssociations(context.Context, domain.CompetitorID) ([]domain.CompetitorAssociation, error)
	RevokeAssociation(context.Context, domain.CompetitorID, domain.IdentityID) error
}

func InstallRecoveryHandler(mux *Mux, uc recoveryUseCase) {
	mux.HandleFunc(http.MethodPost, "/competitors/{id}/recovery", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseResourceID[domain.CompetitorID](r.PathValue("id"))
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
	mux.HandleFunc(http.MethodPost, "/grants/exchange", func(w http.ResponseWriter, r *http.Request) {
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
		sessions.SetCookie(r.Context(), w, secret, session.ExpiresAt)
		writeResponse(w, http.StatusOK, confirmation)
	})
	mux.HandleFunc(http.MethodPost, "/grants/complete", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Token     string `json:"token"`
			Confirmed bool   `json:"confirmed"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		competitor, err := uc.Complete(r.Context(), body.Token, body.Confirmed)
		if err != nil {
			handleError(w, err)
			return
		}
		writeResponse(w, http.StatusOK, competitor)
	})
	mux.HandleFunc(http.MethodGet, "/competitors/{id}/associations", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseResourceID[domain.CompetitorID](r.PathValue("id"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		associations, err := uc.ListAssociations(r.Context(), id)
		if err != nil {
			handleError(w, err)
			return
		}
		writeResponse(w, http.StatusOK, associations)
	})
	mux.HandleFunc(http.MethodDelete, "/competitors/{id}/associations/{identityId}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseResourceID[domain.CompetitorID](r.PathValue("id"))
		identityID, identityErr := uuid.Parse(r.PathValue("identityId"))
		if err != nil || identityErr != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := uc.RevokeAssociation(r.Context(), id, identityID); err != nil {
			handleError(w, err)
			return
		}
		writeResponse(w, http.StatusNoContent, nil)
	})
}

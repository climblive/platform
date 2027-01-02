package rest

import (
	"context"
	"net/http"
	"net/netip"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/go-errors/errors"
)

type deviceUseCase interface {
	Start(context.Context, string, netip.Addr) (domain.PairingCode, domain.Session, string, error)
	Approve(context.Context, domain.CompetitionID, string, string, netip.Addr) error
	Status(context.Context) (domain.PairingStatus, error)
	Stop(context.Context) error
	List(context.Context, domain.CompetitionID) ([]domain.RegistrationDevice, error)
	Manage(context.Context, domain.CompetitionID, domain.IdentityID, *string) error
}

func pairingError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidPairing):
		writeResponse(w, http.StatusBadRequest, map[string]string{"code": "invalid_pairing"})
	case errors.Is(err, domain.ErrBadState):
		writeResponse(w, http.StatusConflict, map[string]string{"code": "already_paired"})
	default:
		emailAuthError(w, err)
	}
}

func InstallDeviceHandler(mux *Mux, uc deviceUseCase) {
	mux.HandleFunc(http.MethodDelete, "/devices/pairing", func(w http.ResponseWriter, r *http.Request) {
		if err := uc.Stop(r.Context()); err != nil {
			pairingError(w, err)
			return
		}
		writeResponse(w, http.StatusNoContent, nil)
	})
	mux.HandleFunc(http.MethodPost, "/devices/pairing", func(w http.ResponseWriter, r *http.Request) {
		previous, err := sessions.ReadCookie(r)
		if err != nil || r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		code, session, secret, err := uc.Start(r.Context(), previous, clientIP(r))
		if err != nil {
			pairingError(w, err)
			return
		}
		sessions.SetCookie(r.Context(), w, secret, session.ExpiresAt)
		writeResponse(w, http.StatusOK, code)
	})
	mux.HandleFunc(http.MethodGet, "/devices/pairing", func(w http.ResponseWriter, r *http.Request) {
		status, err := uc.Status(r.Context())
		if err != nil {
			pairingError(w, err)
			return
		}
		writeResponse(w, http.StatusOK, status)
	})
	mux.HandleFunc(http.MethodPost, "/competitions/{id}/devices", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseCompetitionID(r.PathValue("id"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var body struct {
			Code string `json:"code"`
			Name string `json:"name"`
		}
		if !readJSON(w, r, &body) {
			return
		}
		if err := uc.Approve(r.Context(), id, body.Code, body.Name, clientIP(r)); err != nil {
			pairingError(w, err)
			return
		}
		writeResponse(w, http.StatusNoContent, nil)
	})
	mux.HandleFunc(http.MethodGet, "/competitions/{id}/devices", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseCompetitionID(r.PathValue("id"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		devices, err := uc.List(r.Context(), id)
		if err != nil {
			pairingError(w, err)
			return
		}
		writeResponse(w, http.StatusOK, devices)
	})
	manage := func(w http.ResponseWriter, r *http.Request) {
		id, err := parseCompetitionID(r.PathValue("id"))
		identityID, identityErr := uuid.Parse(r.PathValue("identityId"))
		if err != nil || identityErr != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var name *string
		if r.Method == http.MethodPatch {
			var body struct {
				Name string `json:"name"`
			}
			if !readJSON(w, r, &body) {
				return
			}
			name = &body.Name
		}
		if err := uc.Manage(r.Context(), id, identityID, name); err != nil {
			pairingError(w, err)
			return
		}
		writeResponse(w, http.StatusNoContent, nil)
	}
	mux.HandleFunc(http.MethodPatch, "/competitions/{id}/devices/{identityId}", manage)
	mux.HandleFunc(http.MethodDelete, "/competitions/{id}/devices/{identityId}", manage)
}

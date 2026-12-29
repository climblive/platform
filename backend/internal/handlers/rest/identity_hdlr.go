package rest

import (
	"context"
	"net/http"

	"github.com/climblive/platform/backend/internal/domain"
)

type identityUseCase interface {
	GetSelf(ctx context.Context) (domain.IdentityProfile, error)
	GetIdentityProfilesByOrganizer(ctx context.Context, organizerID domain.OrganizerID) ([]domain.IdentityProfile, error)
}

type identityHandler struct {
	identityUseCase identityUseCase
}

func InstallIdentityHandler(mux *Mux, identityUseCase identityUseCase) {
	handler := &identityHandler{
		identityUseCase: identityUseCase,
	}

	mux.HandleFunc("GET", "/identities/self", handler.GetSelf)
	mux.HandleFunc("GET", "/organizers/{organizerID}/identities", handler.GetIdentityProfilesByOrganizer)
}

func (hdlr *identityHandler) GetSelf(w http.ResponseWriter, r *http.Request) {
	profile, err := hdlr.identityUseCase.GetSelf(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}

	writeResponse(w, http.StatusOK, profile)
}

func (hdlr *identityHandler) GetIdentityProfilesByOrganizer(w http.ResponseWriter, r *http.Request) {
	organizerID, err := parseResourceID[domain.OrganizerID](r.PathValue("organizerID"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	profiles, err := hdlr.identityUseCase.GetIdentityProfilesByOrganizer(r.Context(), organizerID)
	if err != nil {
		handleError(w, err)
		return
	}

	writeResponse(w, http.StatusOK, profiles)
}

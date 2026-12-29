package rest

import (
	"context"
	"net/http"

	"github.com/climblive/platform/backend/internal/domain"
)

type ticketUseCase interface {
	GetTicketByCode(ctx context.Context, code string) (domain.Ticket, error)
	GetTicketsByCompetition(ctx context.Context, competitionID domain.CompetitionID) ([]domain.Ticket, error)
	CreateTickets(ctx context.Context, competitionID domain.CompetitionID, number int) ([]domain.Ticket, error)
	ClaimTicket(ctx context.Context, competitionID domain.CompetitionID, code string, request domain.CompetitorRegistrationRequest) (domain.Competitor, error)
}

func InstallTicketHandler(mux *Mux, uc ticketUseCase) {
	mux.HandleFunc("GET", "/codes/{registrationCode}/ticket", func(w http.ResponseWriter, r *http.Request) {
		ticket, err := uc.GetTicketByCode(r.Context(), r.PathValue("registrationCode"))
		if err != nil {
			handleError(w, err)
			return
		}
		writeResponse(w, http.StatusOK, ticket)
	})
	mux.HandleFunc("GET", "/competitions/{competitionID}/tickets", func(w http.ResponseWriter, r *http.Request) {
		competitionID, err := parseCompetitionID(r.PathValue("competitionID"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		tickets, err := uc.GetTicketsByCompetition(r.Context(), competitionID)
		if err != nil {
			handleError(w, err)
			return
		}
		writeResponse(w, http.StatusOK, tickets)
	})
	mux.HandleFunc("POST", "/competitions/{competitionID}/tickets", func(w http.ResponseWriter, r *http.Request) {
		competitionID, err := parseCompetitionID(r.PathValue("competitionID"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var args CreateTicketsArguments
		if !readJSON(w, r, &args) {
			return
		}
		tickets, err := uc.CreateTickets(r.Context(), competitionID, args.Number)
		if err != nil {
			handleError(w, err)
			return
		}
		writeResponse(w, http.StatusCreated, tickets)
	})
	mux.HandleFunc("POST", "/competitions/{competitionID}/tickets/{registrationCode}:claim", func(w http.ResponseWriter, r *http.Request) {
		competitionID, err := parseCompetitionID(r.PathValue("competitionID"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var request domain.CompetitorRegistrationRequest
		if !readJSON(w, r, &request) {
			return
		}
		competitor, err := uc.ClaimTicket(
			r.Context(),
			competitionID,
			r.PathValue("registrationCode"),
			request,
		)
		if err != nil {
			handleError(w, err)
			return
		}
		writeResponse(w, http.StatusCreated, competitor)
	})
}

package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

const streamWriteTimeout = 10 * time.Second

func registrationStream(uc registrationUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseCompetitionID(r.PathValue("id"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		controller := http.NewResponseController(w)
		started := false
		writeEvent := func(event string, data any) error {
			if err := r.Context().Err(); err != nil {
				return err
			}
			payload, err := json.Marshal(data)
			if err != nil {
				return err
			}
			if err := controller.SetWriteDeadline(time.Now().Add(streamWriteTimeout)); err != nil {
				return err
			}
			if !started {
				w.Header().Set("Content-Type", "text/event-stream")
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("X-Accel-Buffering", "no")
				started = true
			}
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, payload); err != nil {
				return err
			}
			return controller.Flush()
		}
		err = uc.Stream(r.Context(), id, func(grant domain.SignedToken) error {
			return writeEvent("grant", grant)
		})
		if !started {
			if !errors.Is(err, context.Canceled) {
				handleError(w, err)
			}
			return
		}
		if errors.Is(
			err,
			domain.ErrNotAuthenticated,
		) || errors.Is(
			err,
			domain.ErrNotAuthorized,
		) || errors.Is(
			err,
			domain.ErrNoOwnership,
		) {
			_ = writeEvent("stopped", struct{}{})
		}
	}
}

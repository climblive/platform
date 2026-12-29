package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type streamUseCase struct {
	registrationUseCase
	stream func(context.Context, domain.CompetitionID, func(domain.SignedToken) error) error
}

func (u streamUseCase) Stream(ctx context.Context, id domain.CompetitionID, send func(domain.SignedToken) error) error {
	return u.stream(ctx, id, send)
}

type streamWriter struct {
	*httptest.ResponseRecorder
	deadline time.Time
	flushes  int
	writeErr error
	flushErr error
	blocked  bool
}

func (w *streamWriter) SetWriteDeadline(deadline time.Time) error {
	w.deadline = deadline
	return nil
}

func (w *streamWriter) Write(data []byte) (int, error) {
	if w.blocked {
		time.Sleep(time.Until(w.deadline) + time.Nanosecond)
		return 0, os.ErrDeadlineExceeded
	}
	if w.writeErr != nil {
		return 0, w.writeErr
	}
	return w.ResponseRecorder.Write(data)
}

func TestRegistrationStreamBoundsSlowWrites(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := &streamWriter{ResponseRecorder: httptest.NewRecorder(), blocked: true}
		start := time.Now()
		uc := streamUseCase{stream: func(ctx context.Context, id domain.CompetitionID, send func(domain.SignedToken) error) error {
			err := send(domain.SignedToken{})
			assert.ErrorIs(t, err, os.ErrDeadlineExceeded)
			return err
		}}
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.SetPathValue("id", uuid.NewV4().String())
		registrationStream(uc)(w, r)
		assert.Equal(t, start.Add(streamWriteTimeout+time.Nanosecond), time.Now())
		assert.Equal(t, 0, w.flushes)
	})
}

func (w *streamWriter) FlushError() error {
	w.flushes++
	return w.flushErr
}

type streamWrapper struct{ http.ResponseWriter }

func (w streamWrapper) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func TestRegistrationStreamFlushesWithSlidingBoundedDeadlines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		id := uuid.NewV4()
		w := &streamWriter{ResponseRecorder: httptest.NewRecorder()}
		uc := streamUseCase{stream: func(ctx context.Context, actual domain.CompetitionID, send func(domain.SignedToken) error) error {
			assert.Equal(t, id, actual)
			for range 8 {
				require.NoError(
					t,
					send(domain.SignedToken{
						Token:     "fictional-grant",
						ExpiresAt: time.Now().Add(30 * time.Second),
					}),
				)
				assert.Equal(t, time.Now().Add(streamWriteTimeout), w.deadline)
				time.Sleep(5 * time.Second)
			}
			return context.DeadlineExceeded
		}}
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.SetPathValue("id", id.String())
		registrationStream(uc)(streamWrapper{w}, r)
		assert.Equal(t, "text/event-stream", w.Header().Get("Content-Type"))
		assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
		assert.Equal(t, "no", w.Header().Get("X-Accel-Buffering"))
		assert.Equal(t, 8, w.flushes)
		assert.Equal(t, 8, strings.Count(w.Body.String(), "event: grant\n"))
	})
}

func TestRegistrationStreamPropagatesWriteAndFlushErrors(t *testing.T) {
	for _, stage := range []string{"write", "flush"} {
		t.Run(stage, func(t *testing.T) {
			w := &streamWriter{ResponseRecorder: httptest.NewRecorder()}
			if stage == "write" {
				w.writeErr = assert.AnError
			} else {
				w.flushErr = assert.AnError
			}
			uc := streamUseCase{stream: func(ctx context.Context, id domain.CompetitionID, send func(domain.SignedToken) error) error {
				err := send(domain.SignedToken{})
				assert.ErrorIs(t, err, assert.AnError)
				return err
			}}
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.SetPathValue("id", uuid.NewV4().String())
			registrationStream(uc)(w, r)
		})
	}
}

func TestRegistrationStreamSignalsRevocationWithoutCredentialReplay(t *testing.T) {
	w := &streamWriter{ResponseRecorder: httptest.NewRecorder()}
	uc := streamUseCase{stream: func(ctx context.Context, id domain.CompetitionID, send func(domain.SignedToken) error) error {
		require.NoError(t, send(domain.SignedToken{Token: "fictional-grant"}))
		return domain.ErrNotAuthenticated
	}}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.SetPathValue("id", uuid.NewV4().String())
	r.Header.Set("Last-Event-ID", "not-a-credential")
	registrationStream(uc)(w, r)
	assert.Contains(t, w.Body.String(), "event: stopped\ndata: {}\n\n")
	assert.NotContains(t, w.Body.String(), "not-a-credential")
}

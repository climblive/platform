package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type controlledWriter struct {
	*httptest.ResponseRecorder
	deadline time.Time
	flushErr error
}

func (w *controlledWriter) SetWriteDeadline(deadline time.Time) error {
	w.deadline = deadline
	return nil
}

func (w *controlledWriter) FlushError() error { return w.flushErr }

func TestAccessLogPreservesStreamingDeadlinesAndFlushErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := &controlledWriter{ResponseRecorder: httptest.NewRecorder(), flushErr: assert.AnError}
		accessLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			controller := http.NewResponseController(w)
			deadline := time.Now().Add(10 * time.Second)
			require.NoError(t, controller.SetWriteDeadline(deadline))
			assert.ErrorIs(t, controller.Flush(), assert.AnError)
		})).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/stream", nil))
		assert.Equal(t, time.Now().Add(10*time.Second), w.deadline)
	})
}

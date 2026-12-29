package fakeemail

import (
	"context"
	"sync"
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestProviderCapturesConcurrentDeliveries(t *testing.T) {
	var provider Provider
	var workers sync.WaitGroup
	errors := make(chan error, 20)
	for range 20 {
		workers.Go(func() { errors <- provider.SendCode(t.Context(), "Local@EXAMPLE.TEST", "012345") })
	}
	workers.Wait()
	close(errors)
	for err := range errors {
		require.NoError(t, err)
	}
	deliveries := provider.Deliveries()
	require.Len(t, deliveries, 20)
	require.Equal(t, Delivery{Recipient: "Local@example.test", Code: "012345"}, deliveries[0])
	deliveries[0].Code = "changed"
	require.Equal(t, "012345", provider.Deliveries()[0].Code)
}

func TestProviderDoesNotCaptureInvalidOrCanceledDelivery(t *testing.T) {
	var provider Provider
	require.ErrorIs(
		t,
		provider.SendCode(
			t.Context(),
			"user@example.test\r\nBcc: other@example.test",
			"123456",
		),
		domain.ErrInvalidData,
	)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, provider.SendCode(ctx, "user@example.test", "123456"), context.Canceled)
	require.Empty(t, provider.Deliveries())
}

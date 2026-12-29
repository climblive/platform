package domain_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegistrationDeviceLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		competition := domain.Competition{TimeEnd: time.Now().Add(time.Hour), GracePeriod: time.Minute}
		expiry, err := domain.RegistrationDeviceExpiry(competition)
		require.NoError(t, err)
		assert.Equal(t, competition.TimeEnd.Add(time.Minute), expiry)
		time.Sleep(time.Hour + time.Minute + time.Nanosecond)
		_, err = domain.RegistrationDeviceExpiry(competition)
		assert.ErrorIs(t, err, domain.ErrCompetitionEnded)
	})
}

func TestRegistrationDeviceRequiresDefinedUnarchivedLifecycle(t *testing.T) {
	_, err := domain.RegistrationDeviceExpiry(domain.Competition{})
	assert.ErrorIs(t, err, domain.ErrNotAllowed)
	_, err = domain.RegistrationDeviceExpiry(domain.Competition{
		TimeEnd:    time.Now().Add(time.Hour),
		ArchivedAt: time.Now(),
	})
	assert.ErrorIs(t, err, domain.ErrNotAllowed)
}

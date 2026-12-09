package validators_test

import (
	"strings"
	"testing"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/stretchr/testify/assert"
)

func TestCompetitorValidator(t *testing.T) {
	validator := validators.CompetitorValidator{}

	validCompetitor := func() domain.Competitor {
		return domain.Competitor{Name: "Test Competitor"}
	}

	t.Run("ValidData", func(t *testing.T) {
		err := validator.Validate(validCompetitor())
		assert.NoError(t, err)
	})

	t.Run("NameAtMaximumLength", func(t *testing.T) {
		competitor := validCompetitor()
		competitor.Name = strings.Repeat("🧗", 64)

		err := validator.Validate(competitor)
		assert.NoError(t, err)
	})

	t.Run("NameTooLong", func(t *testing.T) {
		competitor := validCompetitor()
		competitor.Name = strings.Repeat("🧗", 65)

		err := validator.Validate(competitor)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("ScrubDeadlineAtTimestampLimits", func(t *testing.T) {
		for _, timestamp := range []int64{domain.MinTimestampUnix, domain.MaxTimestampUnix} {
			competitor := validCompetitor()
			competitor.ScrubBefore = time.Unix(timestamp, 0)

			err := validator.Validate(competitor)
			assert.NoError(t, err)
		}
	})

	t.Run("ScrubDeadlineBeforeTimestampRange", func(t *testing.T) {
		competitor := validCompetitor()
		competitor.ScrubBefore = time.Unix(domain.MinTimestampUnix, 0).Add(-time.Nanosecond)

		err := validator.Validate(competitor)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("ScrubDeadlineExceedsTimestampRange", func(t *testing.T) {
		competitor := validCompetitor()
		competitor.ScrubBefore = time.Unix(domain.MaxTimestampUnix, 0).Add(time.Second)

		err := validator.Validate(competitor)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})
}

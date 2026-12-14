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

	t.Run("NameTooLong", func(t *testing.T) {
		competitor := validCompetitor()
		competitor.Name = strings.Repeat("🧗", 65)

		err := validator.Validate(competitor)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("ScrubDeadlineBeforeTimestampRange", func(t *testing.T) {
		competitor := validCompetitor()
		competitor.ScrubBefore = time.Unix(1, 0).Add(-time.Nanosecond)

		err := validator.Validate(competitor)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("ScrubDeadlineExceedsTimestampRange", func(t *testing.T) {
		competitor := validCompetitor()
		competitor.ScrubBefore = time.Unix(2_147_483_647, 0).Add(time.Nanosecond)

		err := validator.Validate(competitor)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})
}

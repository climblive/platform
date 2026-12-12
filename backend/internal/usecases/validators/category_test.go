package validators_test

import (
	"strings"
	"testing"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/stretchr/testify/assert"
)

func TestCategoryValidator(t *testing.T) {
	validator := validators.CategoryValidator{}

	validCategory := func() domain.Category {
		return domain.Category{
			Name:        "Females",
			Description: "Female climbers",
			TimeBegin:   time.Unix(1, 0),
			TimeEnd:     time.Unix(1, 0).Add(time.Hour),
		}
	}

	validCategoryAtLatestTime := func() domain.Category {
		category := validCategory()
		category.TimeEnd = time.Unix(2_147_483_647, 0).Add(-90 * 24 * time.Hour)
		category.TimeBegin = category.TimeEnd.Add(-time.Hour)
		return category
	}

	t.Run("ValidData", func(t *testing.T) {
		err := validator.Validate(validCategory())
		assert.NoError(t, err)
	})

	t.Run("EmptyName", func(t *testing.T) {
		category := validCategory()
		category.Name = whitespaceCharacters

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("NameTooLong", func(t *testing.T) {
		category := validCategory()
		category.Name = strings.Repeat("a", 46)

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("DescriptionTooLong", func(t *testing.T) {
		category := validCategory()
		category.Description = strings.Repeat("a", 256)

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("MissingDates", func(t *testing.T) {
		category := validCategory()
		category.TimeBegin = time.Time{}
		category.TimeEnd = time.Time{}

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("EqualDates", func(t *testing.T) {
		category := validCategory()
		category.TimeEnd = category.TimeBegin

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("BeforeMinimumTimestamp", func(t *testing.T) {
		category := validCategory()
		category.TimeBegin = time.Unix(0, 0)

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("RetentionExceedsTimestampLimit", func(t *testing.T) {
		category := validCategoryAtLatestTime()
		category.TimeEnd = category.TimeEnd.Add(time.Nanosecond)

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("TimeEndBeforeTimeBegin", func(t *testing.T) {
		category := validCategory()
		category.TimeEnd = category.TimeBegin.Add(-time.Nanosecond)

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("TotalDurationExceeding31Days", func(t *testing.T) {
		category := validCategory()
		category.TimeEnd = category.TimeBegin.Add(31*24*time.Hour + time.Nanosecond)

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})
}

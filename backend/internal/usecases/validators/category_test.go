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
	now := time.Now()

	validator := validators.CategoryValidator{}

	validCategory := func() domain.Category {
		return domain.Category{
			Name:        "Females",
			Description: "Female climbers",
			TimeBegin:   now,
			TimeEnd:     now.Add(time.Hour),
		}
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

	t.Run("NameAtMaximumLength", func(t *testing.T) {
		category := validCategory()
		category.Name = strings.Repeat("🧗", 45)

		err := validator.Validate(category)
		assert.NoError(t, err)
	})

	t.Run("NameTooLong", func(t *testing.T) {
		category := validCategory()
		category.Name = strings.Repeat("a", 46)

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("DescriptionAtMaximumLength", func(t *testing.T) {
		category := validCategory()
		category.Description = strings.Repeat("🧗", 255)

		err := validator.Validate(category)
		assert.NoError(t, err)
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

	t.Run("MinimumTimestamp", func(t *testing.T) {
		category := validCategory()
		category.TimeBegin = time.Unix(1, 0)
		category.TimeEnd = category.TimeBegin.Add(time.Hour)

		err := validator.Validate(category)
		assert.NoError(t, err)
	})

	t.Run("BeforeMinimumTimestamp", func(t *testing.T) {
		category := validCategory()
		category.TimeBegin = time.Unix(0, 0)
		category.TimeEnd = category.TimeBegin.Add(time.Hour)

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("MaximumEndWithRetention", func(t *testing.T) {
		category := validCategory()
		category.TimeEnd = time.Unix(domain.MaxTimestampUnix, 0).Add(-domain.MaxNameRetentionTime)
		category.TimeBegin = category.TimeEnd.Add(-time.Hour)

		err := validator.Validate(category)
		assert.NoError(t, err)
	})

	t.Run("RetentionExceedsTimestampLimit", func(t *testing.T) {
		category := validCategory()
		category.TimeEnd = time.Unix(domain.MaxTimestampUnix, 0).Add(-domain.MaxNameRetentionTime + time.Nanosecond)
		category.TimeBegin = category.TimeEnd.Add(-time.Hour)

		err := validator.Validate(category)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("YearOutsideTimestampRange", func(t *testing.T) {
		category := validCategory()
		category.TimeBegin = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
		category.TimeEnd = category.TimeBegin.Add(time.Hour)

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

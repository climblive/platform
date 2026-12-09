package validators_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/stretchr/testify/assert"
)

func TestCompetitorCountValidator(t *testing.T) {
	validator := validators.CompetitorCountValidator{}

	t.Run("ValidCounts", func(t *testing.T) {
		for _, number := range []int{1, 500} {
			err := validator.Validate(number)
			assert.NoError(t, err)
		}
	})

	t.Run("InvalidCounts", func(t *testing.T) {
		for _, number := range []int{math.MinInt, -1, 0, 501, math.MaxInt} {
			t.Run(fmt.Sprint(number), func(t *testing.T) {
				err := validator.Validate(number)

				assert.ErrorIs(t, err, domain.ErrInvalidData)
				assert.True(t, validator.IsValidationError(err))
			})
		}
	})
}

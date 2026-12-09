package validators_test

import (
	"strings"
	"testing"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/stretchr/testify/assert"
)

func TestOrganizerValidator(t *testing.T) {
	validator := validators.OrganizerValidator{}

	validOrganizer := func() domain.Organizer {
		return domain.Organizer{Name: "Test Organizer"}
	}

	t.Run("ValidData", func(t *testing.T) {
		err := validator.Validate(validOrganizer())
		assert.NoError(t, err)
	})

	t.Run("EmptyName", func(t *testing.T) {
		organizer := validOrganizer()
		organizer.Name = whitespaceCharacters

		err := validator.Validate(organizer)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})

	t.Run("NameAtMaximumLength", func(t *testing.T) {
		organizer := validOrganizer()
		organizer.Name = strings.Repeat("🧗", 32)

		err := validator.Validate(organizer)
		assert.NoError(t, err)
	})

	t.Run("NameTooLong", func(t *testing.T) {
		organizer := validOrganizer()
		organizer.Name = strings.Repeat("🧗", 33)

		err := validator.Validate(organizer)

		assert.ErrorIs(t, err, domain.ErrInvalidData)
		assert.True(t, validator.IsValidationError(err))
	})
}

package validators

import (
	"strings"
	"unicode/utf8"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

var errOrganizerConstraintViolation = errors.New("constraint violation")

type OrganizerValidator struct {
}

func (v OrganizerValidator) Validate(organizer domain.Organizer) error {
	switch {
	case len(strings.TrimSpace(organizer.Name)) < 1:
		fallthrough
	case utf8.RuneCountInString(organizer.Name) > domain.MaxOrganizerNameLength:
		return errors.Errorf("%w: %w", domain.ErrInvalidData, errOrganizerConstraintViolation)
	}

	return nil
}

func (v OrganizerValidator) IsValidationError(err error) bool {
	return errors.Is(err, errOrganizerConstraintViolation)
}

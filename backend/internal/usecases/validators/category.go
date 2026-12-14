package validators

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

var errCategoryConstraintViolation = errors.New("constraint violation")

type CategoryValidator struct {
}

func (v CategoryValidator) Validate(category domain.Category) error {
	switch {
	case len(strings.TrimSpace(category.Name)) < 1:
		fallthrough
	case utf8.RuneCountInString(category.Name) > 45:
		fallthrough
	case utf8.RuneCountInString(category.Description) > 255:
		fallthrough
	case category.TimeBegin.Before(time.Unix(1, 0)):
		fallthrough
	case category.TimeEnd.Add(90 * 24 * time.Hour).After(time.Unix(2_147_483_647, 0)):
		fallthrough
	case !category.TimeEnd.After(category.TimeBegin):
		fallthrough
	case category.TimeEnd.Sub(category.TimeBegin) > 31*24*time.Hour:
		return errors.Errorf("%w: %w", domain.ErrInvalidData, errCategoryConstraintViolation)
	}

	return nil
}

func (v CategoryValidator) IsValidationError(err error) bool {
	return errors.Is(err, errCategoryConstraintViolation)
}

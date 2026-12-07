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
	case utf8.RuneCountInString(category.Name) > domain.MaxCategoryNameLength:
		fallthrough
	case utf8.RuneCountInString(category.Description) > domain.MaxCategoryDescriptionLength:
		fallthrough
	case category.TimeBegin.Before(time.Unix(domain.MinTimestampUnix, 0)):
		fallthrough
	case category.TimeEnd.Add(domain.MaxNameRetentionTime).After(time.Unix(domain.MaxTimestampUnix, 0)):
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

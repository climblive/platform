package validators

import (
	"time"
	"unicode/utf8"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

var errCompetitorConstraintViolation = errors.New("constraint violation")

type CompetitorValidator struct {
}

func (v CompetitorValidator) Validate(competitor domain.Competitor) error {
	switch {
	case utf8.RuneCountInString(competitor.Name) > domain.MaxCompetitorNameLength:
		fallthrough
	case !competitor.ScrubBefore.IsZero() && competitor.ScrubBefore.Before(time.Unix(domain.MinTimestampUnix, 0)):
		fallthrough
	case competitor.ScrubBefore.After(time.Unix(domain.MaxTimestampUnix, 0)):
		return errors.Errorf("%w: %w", domain.ErrInvalidData, errCompetitorConstraintViolation)
	}

	return nil
}

func (v CompetitorValidator) IsValidationError(err error) bool {
	return errors.Is(err, errCompetitorConstraintViolation)
}

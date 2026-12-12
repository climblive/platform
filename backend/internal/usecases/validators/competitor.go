package validators

import (
	"strings"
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
	case !competitor.Entered.IsZero() && competitor.ScrubbedAt.IsZero() && strings.TrimSpace(competitor.Name) == "":
		fallthrough
	case utf8.RuneCountInString(competitor.Name) > 64:
		fallthrough
	case !competitor.ScrubBefore.IsZero() && competitor.ScrubBefore.Before(time.Unix(1, 0)):
		fallthrough
	case competitor.ScrubBefore.After(time.Unix(2_147_483_647, 0)):
		return errors.Errorf("%w: %w", domain.ErrInvalidData, errCompetitorConstraintViolation)
	}

	return nil
}

func (v CompetitorValidator) IsValidationError(err error) bool {
	return errors.Is(err, errCompetitorConstraintViolation)
}

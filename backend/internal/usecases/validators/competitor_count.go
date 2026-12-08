package validators

import (
	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

var errCompetitorCountConstraintViolation = errors.New("constraint violation")

type CompetitorCountValidator struct {
}

func (v CompetitorCountValidator) Validate(number int) error {
	if number < 1 || number > domain.MaxCompetitorsPerCompetition {
		return errors.Errorf("%w: %w", domain.ErrInvalidData, errCompetitorCountConstraintViolation)
	}

	return nil
}

func (v CompetitorCountValidator) IsValidationError(err error) bool {
	return errors.Is(err, errCompetitorCountConstraintViolation)
}

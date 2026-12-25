package usecases

import (
	"context"
	"strings"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/usecases/validators"
	"github.com/go-errors/errors"
)

const maxProblemsPerCompetition = 200

type problemUseCaseRepository interface {
	domain.Transactor

	GetProblemsByCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) ([]domain.Problem, error)
	StoreProblem(ctx context.Context, tx domain.Transaction, problem domain.Problem) (domain.Problem, error)
	GetProblem(ctx context.Context, tx domain.Transaction, problemID domain.ProblemID) (domain.Problem, error)
	GetProblemByLabel(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID, problemLabel string) (domain.Problem, error)
	GetCompetition(ctx context.Context, tx domain.Transaction, competitionID domain.CompetitionID) (domain.Competition, error)
	DeleteProblem(ctx context.Context, tx domain.Transaction, problemID domain.ProblemID) error
	GetTicksByProblem(ctx context.Context, tx domain.Transaction, problemID domain.ProblemID) ([]domain.Tick, error)
}

type ProblemUseCase struct {
	Authorizer  domain.Authorizer
	Repo        problemUseCaseRepository
	EventBroker domain.EventBroker
}

func (uc *ProblemUseCase) GetProblem(ctx context.Context, problemID domain.ProblemID) (domain.Problem, error) {
	problem, err := uc.Repo.GetProblem(ctx, nil, problemID)
	if err != nil {
		return domain.Problem{}, errors.Wrap(err, 0)
	}

	if err := uc.Authorizer.Authorize(ctx, domain.ManageCompetition, domain.ProblemScope(problem)); err != nil {
		return domain.Problem{}, errors.Wrap(err, 0)
	}

	return problem, nil
}

func (uc *ProblemUseCase) GetProblemsByCompetition(ctx context.Context, competitionID domain.CompetitionID) ([]domain.Problem, error) {
	problems, err := uc.Repo.GetProblemsByCompetition(ctx, nil, competitionID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	return problems, nil
}

func (uc *ProblemUseCase) PatchProblem(ctx context.Context, problemID domain.ProblemID, patch domain.ProblemPatch) (domain.Problem, error) {
	var mty domain.Problem

	problem, err := uc.Repo.GetProblem(ctx, nil, problemID)
	if err != nil {
		return mty, errors.Wrap(err, 0)
	}

	err = uc.Authorizer.Authorize(ctx, domain.ManageCompetition, domain.ProblemScope(problem))
	if err != nil {
		return mty, errors.Wrap(err, 0)
	}

	problemUpdatedEventBaseline := domain.ProblemUpdatedEvent{
		ProblemID:          problem.ID,
		Label:              problem.Label,
		HoldColorPrimary:   problem.HoldColorPrimary,
		HoldColorSecondary: problem.HoldColorSecondary,
		Description:        problem.Description,
		Zone1Enabled:       problem.Zone1Enabled,
		Zone2Enabled:       problem.Zone2Enabled,

		ProblemValue: problem.ProblemValue,
	}

	if patch.Label.PresentAndDistinct(problem.Label) {
		_, err = uc.Repo.GetProblemByLabel(ctx, nil, problem.CompetitionID, patch.Label.Value)
		switch {
		case err == nil:
			return domain.Problem{}, errors.Wrap(domain.ErrDuplicate, 0)
		case errors.Is(err, domain.ErrNotFound):
		default:
			return domain.Problem{}, errors.Wrap(err, 0)
		}

		problem.Label = patch.Label.Value
	}

	if patch.HoldColorPrimary.Present {
		problem.HoldColorPrimary = strings.TrimSpace(patch.HoldColorPrimary.Value)
	}

	if patch.HoldColorSecondary.Present {
		problem.HoldColorSecondary = strings.TrimSpace(patch.HoldColorSecondary.Value)
	}

	if patch.Description.Present {
		problem.Description = strings.TrimSpace(patch.Description.Value)
	}

	if patch.Zone1Enabled.Present {
		problem.Zone1Enabled = patch.Zone1Enabled.Value
	}

	if patch.Zone2Enabled.Present {
		problem.Zone2Enabled = patch.Zone2Enabled.Value
	}

	if patch.PointsTop.Present {
		problem.PointsTop = patch.PointsTop.Value
	}

	if patch.PointsZone1.Present {
		problem.PointsZone1 = patch.PointsZone1.Value
	}

	if patch.PointsZone2.Present {
		problem.PointsZone2 = patch.PointsZone2.Value
	}

	if patch.FlashBonus.Present {
		problem.FlashBonus = patch.FlashBonus.Value
	}

	if err := (validators.ProblemValidator{}).Validate(problem); err != nil {
		return mty, errors.Wrap(err, 0)
	}

	if _, err = uc.Repo.StoreProblem(ctx, nil, problem); err != nil {
		return mty, errors.Wrap(err, 0)
	}

	event := domain.ProblemUpdatedEvent{
		ProblemID:          problem.ID,
		Label:              problem.Label,
		HoldColorPrimary:   problem.HoldColorPrimary,
		HoldColorSecondary: problem.HoldColorSecondary,
		Description:        problem.Description,
		Zone1Enabled:       problem.Zone1Enabled,
		Zone2Enabled:       problem.Zone2Enabled,

		ProblemValue: problem.ProblemValue,
	}

	if event != problemUpdatedEventBaseline {
		uc.EventBroker.Dispatch(problem.CompetitionID, event)
	}

	return problem, nil
}

func (uc *ProblemUseCase) CreateProblem(ctx context.Context, competitionID domain.CompetitionID, tmpl domain.ProblemTemplate) (domain.Problem, error) {
	competition, err := uc.Repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Problem{}, errors.Wrap(err, 0)
	}

	err = uc.Authorizer.Authorize(ctx, domain.ManageCompetition, domain.CompetitionScope(competition))
	if err != nil {
		return domain.Problem{}, errors.Wrap(err, 0)
	}

	problems, err := uc.Repo.GetProblemsByCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.Problem{}, errors.Wrap(err, 0)
	}

	if len(problems) >= maxProblemsPerCompetition {
		return domain.Problem{}, errors.New(domain.ErrLimitExceeded)
	}

	_, err = uc.Repo.GetProblemByLabel(ctx, nil, competitionID, tmpl.Label)
	switch {
	case err == nil:
		return domain.Problem{}, errors.Wrap(domain.ErrDuplicate, 0)
	case errors.Is(err, domain.ErrNotFound):
	default:
		return domain.Problem{}, errors.Wrap(err, 0)
	}

	problem := domain.Problem{
		ID:                 0,
		Ownership:          competition.Ownership,
		CompetitionID:      competitionID,
		Label:              tmpl.Label,
		HoldColorPrimary:   strings.TrimSpace(tmpl.HoldColorPrimary),
		HoldColorSecondary: strings.TrimSpace(tmpl.HoldColorSecondary),
		Description:        strings.TrimSpace(tmpl.Description),
		Zone1Enabled:       tmpl.Zone1Enabled,
		Zone2Enabled:       tmpl.Zone2Enabled,
		ProblemValue:       tmpl.ProblemValue,
	}

	if err := (validators.ProblemValidator{}).Validate(problem); err != nil {
		return domain.Problem{}, errors.Wrap(err, 0)
	}

	createdProblem, err := uc.Repo.StoreProblem(ctx, nil, problem)
	if err != nil {
		return domain.Problem{}, errors.Wrap(err, 0)
	}

	event := domain.ProblemAddedEvent{
		ProblemID:          createdProblem.ID,
		Label:              createdProblem.Label,
		HoldColorPrimary:   createdProblem.HoldColorPrimary,
		HoldColorSecondary: createdProblem.HoldColorSecondary,
		Description:        createdProblem.Description,
		Zone1Enabled:       createdProblem.Zone1Enabled,
		Zone2Enabled:       createdProblem.Zone2Enabled,

		ProblemValue: problem.ProblemValue,
	}

	uc.EventBroker.Dispatch(problem.CompetitionID, event)

	return createdProblem, nil
}

func (uc *ProblemUseCase) DeleteProblem(ctx context.Context, problemID domain.ProblemID) error {
	problem, err := uc.Repo.GetProblem(ctx, nil, problemID)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	if err := uc.Authorizer.Authorize(ctx, domain.ManageCompetition, domain.ProblemScope(problem)); err != nil {
		return errors.Wrap(err, 0)
	}

	ticks, err := uc.Repo.GetTicksByProblem(ctx, nil, problemID)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	if len(ticks) > 0 {
		return errors.Wrap(domain.ErrNotAllowed, 0)
	}

	err = uc.Repo.DeleteProblem(ctx, nil, problemID)
	if err != nil {
		return errors.Wrap(err, 0)
	}

	event := domain.ProblemDeletedEvent{
		ProblemID: problem.ID,
	}

	uc.EventBroker.Dispatch(problem.CompetitionID, event)

	return nil
}

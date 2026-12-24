package authorizer

import (
	"context"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

func (a *Authorizer) Authorize(ctx context.Context, permission domain.Permission, resource domain.Resource) error {
	if !domain.PermissionApplies(permission, resource) {
		return errors.Wrap(domain.ErrNotAuthorized, 0)
	}
	if _, err := a.GetAuthentication(ctx); err != nil {
		return errors.Wrap(err, 0)
	}
	ownership, err := a.resolveOwnership(ctx, resource)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	role, err := a.HasOwnership(ctx, ownership)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if !domain.RoleAllows(role, permission) {
		return errors.Errorf("%w: %w", domain.ErrNotAuthorized, domain.ErrInsufficientRole)
	}
	return nil
}

func (a *Authorizer) resolveOwnership(ctx context.Context, resource domain.Resource) (domain.OwnershipData, error) {
	var competitionID domain.CompetitionID
	var competitorID domain.CompetitorID
	switch resource := resource.(type) {
	case domain.PlatformResource:
		return domain.OwnershipData{}, nil
	case domain.Organizer:
		if resource.ID <= 0 {
			return domain.OwnershipData{}, errors.Wrap(domain.ErrNotAuthorized, 0)
		}
		organizer, err := a.repo.GetOrganizer(ctx, nil, resource.ID)
		if err != nil {
			return domain.OwnershipData{}, errors.Wrap(err, 0)
		}
		return domain.OwnershipData{OrganizerID: organizer.ID, CompetitorID: nil}, nil
	case domain.Competition:
		competitionID = resource.ID
	case domain.Competitor:
		if resource.ID <= 0 {
			return domain.OwnershipData{}, errors.Wrap(domain.ErrNotAuthorized, 0)
		}
		competitor, err := a.repo.GetCompetitor(ctx, nil, resource.ID)
		if err != nil {
			return domain.OwnershipData{}, errors.Wrap(err, 0)
		}
		competitionID, competitorID = competitor.CompetitionID, competitor.ID
	case domain.Category:
		if resource.ID <= 0 {
			return domain.OwnershipData{}, errors.Wrap(domain.ErrNotAuthorized, 0)
		}
		category, err := a.repo.GetCategory(ctx, nil, resource.ID)
		if err != nil {
			return domain.OwnershipData{}, errors.Wrap(err, 0)
		}
		competitionID = category.CompetitionID
	case domain.Problem:
		if resource.ID <= 0 {
			return domain.OwnershipData{}, errors.Wrap(domain.ErrNotAuthorized, 0)
		}
		problem, err := a.repo.GetProblem(ctx, nil, resource.ID)
		if err != nil {
			return domain.OwnershipData{}, errors.Wrap(err, 0)
		}
		competitionID = problem.CompetitionID
	case domain.Tick:
		if resource.ID <= 0 {
			return domain.OwnershipData{}, errors.Wrap(domain.ErrNotAuthorized, 0)
		}
		tick, err := a.repo.GetTick(ctx, nil, resource.ID)
		if err != nil {
			return domain.OwnershipData{}, errors.Wrap(err, 0)
		}
		if tick.Ownership.CompetitorID == nil {
			return domain.OwnershipData{}, errors.Wrap(domain.ErrRepositoryIntegrityViolation, 0)
		}
		competitor, err := a.repo.GetCompetitor(ctx, nil, *tick.Ownership.CompetitorID)
		if err != nil {
			return domain.OwnershipData{}, errors.Wrap(err, 0)
		}
		if competitor.CompetitionID != tick.CompetitionID {
			return domain.OwnershipData{}, errors.Wrap(domain.ErrRepositoryIntegrityViolation, 0)
		}
		competitionID, competitorID = competitor.CompetitionID, competitor.ID
	case domain.Raffle:
		if resource.ID <= 0 {
			return domain.OwnershipData{}, errors.Wrap(domain.ErrNotAuthorized, 0)
		}
		raffle, err := a.repo.GetRaffle(ctx, nil, resource.ID)
		if err != nil {
			return domain.OwnershipData{}, errors.Wrap(err, 0)
		}
		competitionID = raffle.CompetitionID
	default:
		return domain.OwnershipData{}, errors.Wrap(domain.ErrNotAuthorized, 0)
	}
	if competitionID == (domain.CompetitionID{}) {
		return domain.OwnershipData{}, errors.Wrap(domain.ErrNotAuthorized, 0)
	}
	competition, err := a.repo.GetCompetition(ctx, nil, competitionID)
	if err != nil {
		return domain.OwnershipData{}, errors.Wrap(err, 0)
	}
	ownership := domain.OwnershipData{OrganizerID: competition.Ownership.OrganizerID, CompetitorID: nil}
	if competitorID != 0 {
		ownership.CompetitorID = &competitorID
	}
	return ownership, nil
}

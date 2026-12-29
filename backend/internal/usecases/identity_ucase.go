package usecases

import (
	"context"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

type identityUseCaseRepository interface {
	domain.Transactor

	GetIdentityProfile(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID) (domain.IdentityProfile, error)
	GetIdentityProfilesByOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) ([]domain.IdentityProfile, error)
	GetAllOrganizers(ctx context.Context, tx domain.Transaction) ([]domain.Organizer, error)
	GetOrganizer(ctx context.Context, tx domain.Transaction, organizerID domain.OrganizerID) (domain.Organizer, error)
}

type IdentityUseCase struct {
	Authorizer domain.Authorizer
	Repo       identityUseCaseRepository
}

func (uc *IdentityUseCase) GetSelf(ctx context.Context) (domain.IdentityProfile, error) {
	authentication, err := uc.Authorizer.GetAuthentication(ctx)
	if err != nil {
		return domain.IdentityProfile{}, errors.Wrap(err, 0)
	}

	if authentication.Identity.ID == (domain.IdentityID{}) || authentication.Identity.Email == "" {
		return domain.IdentityProfile{}, errors.Wrap(domain.ErrNotAuthenticated, 0)
	}

	profile, err := uc.Repo.GetIdentityProfile(ctx, nil, authentication.Identity.ID)
	if err != nil {
		return domain.IdentityProfile{}, errors.Wrap(err, 0)
	}

	if profile.Admin {
		organizers, err := uc.Repo.GetAllOrganizers(ctx, nil)
		if err != nil {
			return domain.IdentityProfile{}, errors.Wrap(err, 0)
		}

		profile.Organizers = organizers
	}

	return profile, nil
}

func (uc *IdentityUseCase) GetIdentityProfilesByOrganizer(ctx context.Context, organizerID domain.OrganizerID) ([]domain.IdentityProfile, error) {
	organizer, err := uc.Repo.GetOrganizer(ctx, nil, organizerID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	if err := uc.Authorizer.Authorize(
		ctx,
		domain.ManageOrganizer,
		organizer,
	); err != nil {
		return nil, errors.Wrap(err, 0)
	}

	profiles, err := uc.Repo.GetIdentityProfilesByOrganizer(ctx, nil, organizerID)
	if err != nil {
		return nil, errors.Wrap(err, 0)
	}

	return profiles, nil
}

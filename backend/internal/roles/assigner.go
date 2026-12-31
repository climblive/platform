package roles

import (
	"context"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

type Repository interface {
	GetCompetition(ctx context.Context, tx domain.Transaction, id domain.CompetitionID) (domain.Competition, error)
	AssignIdentityRegistrationGranter(ctx context.Context, tx domain.Transaction, association domain.IdentityRegistrationGranter) error
	GetIdentity(ctx context.Context, tx domain.Transaction, id domain.IdentityID) (domain.Identity, error)
	GetCompetitor(ctx context.Context, tx domain.Transaction, id domain.CompetitorID) (domain.Competitor, error)
	GetOrganizer(ctx context.Context, tx domain.Transaction, id domain.OrganizerID) (domain.Organizer, error)
	AssignIdentityCompetitor(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, competitionID domain.CompetitionID, competitorID domain.CompetitorID) error
	AssignIdentityOrganizer(ctx context.Context, tx domain.Transaction, identity domain.Identity, organizerID domain.OrganizerID) error
	AssignIdentityAdmin(ctx context.Context, tx domain.Transaction, identity domain.Identity) error
}

type Assigner struct {
	Repo Repository
}

func (a *Assigner) Assign(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, role domain.Role, resource domain.Resource) error {
	if tx == nil || identityID == (domain.IdentityID{}) {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}
	identity, err := a.Repo.GetIdentity(ctx, tx, identityID)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if role == domain.OrganizerRole || role == domain.AdminRole {
		if identity.Email == "" {
			return errors.Wrap(domain.ErrNotAllowed, 0)
		}
		email, err := domain.NormalizeEmail(identity.Email)
		if err != nil || email != identity.Email {
			return errors.Wrap(domain.ErrInvalidData, 0)
		}
	}
	switch role {
	case domain.RegistrationGranterRole:
		resource, ok := resource.(domain.Competition)
		if !ok || resource.ID == (domain.CompetitionID{}) {
			return errors.Wrap(domain.ErrNotAllowed, 0)
		}
		competition, err := a.Repo.GetCompetition(ctx, tx, resource.ID)
		if err != nil {
			return errors.Wrap(err, 0)
		}
		expiry, err := domain.RegistrationDeviceExpiry(competition)
		if err != nil {
			return errors.Wrap(err, 0)
		}
		if err := a.Repo.AssignIdentityRegistrationGranter(
			ctx,
			tx,
			domain.IdentityRegistrationGranter{
				IdentityID:    identityID,
				CompetitionID: competition.ID,
				CreatedAt:     time.Now().UTC(),
				ExpiresAt:     expiry,
				RevokedAt:     time.Time{},
			},
		); err != nil {
			return errors.Wrap(err, 0)
		}
	case domain.CompetitorRole:
		resource, ok := resource.(domain.Competitor)
		if !ok || resource.ID <= 0 {
			return errors.Wrap(domain.ErrNotAllowed, 0)
		}
		competitor, err := a.Repo.GetCompetitor(ctx, tx, resource.ID)
		if err != nil {
			return errors.Wrap(err, 0)
		}
		if err := a.Repo.AssignIdentityCompetitor(
			ctx,
			tx,
			identityID,
			competitor.CompetitionID,
			competitor.ID,
		); err != nil {
			return errors.Wrap(err, 0)
		}
	case domain.OrganizerRole:
		resource, ok := resource.(domain.Organizer)
		if !ok || resource.ID <= 0 {
			return errors.Wrap(domain.ErrNotAllowed, 0)
		}
		organizer, err := a.Repo.GetOrganizer(ctx, tx, resource.ID)
		if err != nil {
			return errors.Wrap(err, 0)
		}
		if err := a.Repo.AssignIdentityOrganizer(ctx, tx, identity, organizer.ID); err != nil {
			return errors.Wrap(err, 0)
		}
	case domain.AdminRole:
		if _, ok := resource.(domain.PlatformResource); !ok {
			return errors.Wrap(domain.ErrNotAllowed, 0)
		}
		if err := a.Repo.AssignIdentityAdmin(ctx, tx, identity); err != nil {
			return errors.Wrap(err, 0)
		}
	default:
		return errors.Wrap(domain.ErrNotAllowed, 0)
	}
	return nil
}

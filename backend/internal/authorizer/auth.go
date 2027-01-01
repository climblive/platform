package authorizer

import (
	"context"
	"net/http"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/go-errors/errors"
)

type contextKey struct{}

type authenticationResult struct {
	identity  domain.Identity
	sessionID domain.SessionID
	err       error
}

type authorizerRepository interface {
	HasIdentityRegistrationGranter(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, competitionID domain.CompetitionID) (bool, error)
	HasIdentityCompetitor(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, competitorID domain.CompetitorID) (bool, error)
	HasIdentityAdmin(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID) (bool, error)
	HasIdentityOrganizer(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, organizerID domain.OrganizerID) (bool, error)
}

type SessionResolver interface {
	Resolve(ctx context.Context, secret string) (domain.Session, domain.Identity, bool, error)
}

type Authorizer struct {
	repo     authorizerRepository
	sessions SessionResolver
}

func NewAuthorizer(repo authorizerRepository, sessions SessionResolver) *Authorizer {
	return &Authorizer{
		repo: repo, sessions: sessions,
	}
}

func (a *Authorizer) HasOwnership(ctx context.Context, resourceOwnership domain.OwnershipData) (domain.AuthRole, error) {
	authenticationResult, ok := ctx.Value(contextKey{}).(authenticationResult)
	if !ok {
		return domain.NilRole, domain.ErrNotAuthenticated
	}

	switch {
	case authenticationResult.err != nil:
		return domain.NilRole, errors.Errorf(
			"%w: %w",
			domain.ErrNotAuthenticated,
			authenticationResult.err,
		)
	case authenticationResult.identity.ID != (domain.IdentityID{}):
		return a.authorizeIdentity(ctx, authenticationResult.identity, resourceOwnership)
	}

	return domain.NilRole, domain.ErrNoOwnership
}

func (a *Authorizer) GetAuthentication(ctx context.Context) (domain.Authentication, error) {
	authenticationResult, ok := ctx.Value(contextKey{}).(authenticationResult)
	if !ok {
		return domain.Authentication{}, domain.ErrNotAuthenticated
	}

	if authenticationResult.err != nil {
		return domain.Authentication{}, errors.Errorf(
			"%w: %w",
			domain.ErrNotAuthenticated,
			authenticationResult.err,
		)
	}

	return domain.Authentication{
		Identity:  authenticationResult.identity,
		SessionID: authenticationResult.sessionID,
	}, nil
}

func (a *Authorizer) authorizeIdentity(ctx context.Context, identity domain.Identity, ownership domain.OwnershipData) (domain.AuthRole, error) {
	if identity.Email == "" {
		return a.authorizeCompetitor(ctx, identity.ID, ownership)
	}
	admin, err := a.repo.HasIdentityAdmin(ctx, nil, identity.ID)
	if err != nil {
		return domain.NilRole, errors.Wrap(err, 0)
	}
	if admin {
		return domain.AdminRole, nil
	}
	if ownership.OrganizerID > 0 {
		organizer, err := a.repo.HasIdentityOrganizer(ctx, nil, identity.ID, ownership.OrganizerID)
		if err != nil {
			return domain.NilRole, errors.Wrap(err, 0)
		}
		if organizer {
			return domain.OrganizerRole, nil
		}
	}
	return a.authorizeCompetitor(ctx, identity.ID, ownership)
}

func (a *Authorizer) authorizeCompetitor(ctx context.Context, identityID domain.IdentityID, ownership domain.OwnershipData) (domain.AuthRole, error) {
	if ownership.CompetitorID != nil {
		allowed, err := a.repo.HasIdentityCompetitor(ctx, nil, identityID, *ownership.CompetitorID)
		if err != nil {
			return domain.NilRole, errors.Wrap(err, 0)
		}
		if allowed {
			return domain.CompetitorRole, nil
		}
	}
	return domain.NilRole, errors.Wrap(domain.ErrNoOwnership, 0)
}

func (a *Authorizer) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := authenticationResult{}
		header := r.Header.Get("Authorization")
		if header != "" {
			result.err = domain.ErrNotAuthenticated
		} else {
			secret, err := sessions.ReadCookie(r)
			result.err = err
			if err == nil && secret != "" {
				session, identity, renewed, err := a.sessions.Resolve(r.Context(), secret)
				result.err = err
				if err == nil {
					result.identity, result.sessionID = identity, session.ID
					if renewed {
						sessions.SetCookie(r.Context(), w, secret, session.ExpiresAt)
					}
				}
			}
		}
		if result.identity.ID == (domain.IdentityID{}) && result.err == nil {
			result.err = domain.ErrNotAuthenticated
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, result)))
	})
}

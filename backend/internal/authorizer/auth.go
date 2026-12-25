package authorizer

import (
	"context"
	"net/http"
	"regexp"
	"strings"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/sessions"
	"github.com/go-errors/errors"
)

type contextKey struct{}

type authenticationResult struct {
	regcode   string
	username  string
	identity  domain.Identity
	sessionID domain.SessionID
	err       error
}

type authorizerRepository interface {
	GetCompetitorByCode(ctx context.Context, tx domain.Transaction, registrationCode string) (domain.Competitor, error)
	GetUsernameByIdentity(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID) (string, error)
	HasIdentityAdmin(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID) (bool, error)
	HasIdentityOrganizer(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, organizerID domain.OrganizerID) (bool, error)
}

type SessionResolver interface {
	Resolve(ctx context.Context, secret string) (domain.Session, domain.Identity, bool, error)
}

type Authorizer struct {
	repo           authorizerRepository
	regcodePattern *regexp.Regexp
	sessions       SessionResolver
}

func NewAuthorizer(repo authorizerRepository, sessions SessionResolver) *Authorizer {
	return &Authorizer{
		repo:           repo,
		regcodePattern: regexp.MustCompile(`^Regcode ([A-Za-z0-9]{8})$`),
		sessions:       sessions,
	}
}

func (a *Authorizer) HasOwnership(ctx context.Context, resourceOwnership domain.OwnershipData) (domain.AuthRole, error) {
	authenticationResult, ok := ctx.Value(contextKey{}).(authenticationResult)
	if !ok {
		return domain.NilRole, domain.ErrNotAuthenticated
	}

	switch {
	case authenticationResult.err != nil:
		return domain.NilRole, errors.Errorf("%w: %w", domain.ErrNotAuthenticated, authenticationResult.err)
	case authenticationResult.regcode != "":
		return a.authorizeByRegCode(ctx, authenticationResult.regcode, resourceOwnership)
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
		return domain.Authentication{}, errors.Errorf("%w: %w", domain.ErrNotAuthenticated, authenticationResult.err)
	}

	return domain.Authentication{
		Regcode:   authenticationResult.regcode,
		Username:  authenticationResult.username,
		Identity:  authenticationResult.identity,
		SessionID: authenticationResult.sessionID,
	}, nil
}

func (a *Authorizer) authorizeByRegCode(ctx context.Context, regcode string, resourceOwnership domain.OwnershipData) (domain.AuthRole, error) {
	competitor, err := a.repo.GetCompetitorByCode(ctx, nil, strings.ToUpper(regcode))
	if err != nil {
		return domain.NilRole, domain.ErrNotAuthorized
	}

	if resourceOwnership.CompetitorID != nil && competitor.ID == *resourceOwnership.CompetitorID {
		return domain.CompetitorRole, nil
	}

	return domain.NilRole, domain.ErrNoOwnership
}

func (a *Authorizer) authorizeIdentity(ctx context.Context, identity domain.Identity, ownership domain.OwnershipData) (domain.AuthRole, error) {
	if identity.Email == "" {
		return domain.NilRole, errors.Wrap(domain.ErrNoOwnership, 0)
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
	return domain.NilRole, errors.Wrap(domain.ErrNoOwnership, 0)
}

func (a *Authorizer) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := authenticationResult{}
		header := r.Header.Get("Authorization")
		if header != "" {
			if matches := a.regcodePattern.FindStringSubmatch(header); matches != nil && len(r.Header.Values("Authorization")) == 1 {
				result.regcode = matches[1]
			} else {
				result.err = domain.ErrNotAuthenticated
			}
		} else {
			secret, err := sessions.ReadCookie(r)
			result.err = err
			if err == nil && secret != "" {
				session, identity, renewed, err := a.sessions.Resolve(r.Context(), secret)
				result.err = err
				if err == nil {
					result.identity, result.sessionID = identity, session.ID
					if identity.Email != "" {
						result.username, result.err = a.repo.GetUsernameByIdentity(r.Context(), nil, identity.ID)
					}
					if renewed {
						sessions.SetCookie(w, secret, session.ExpiresAt)
					}
				}
			}
		}
		if result.regcode == "" && result.identity.ID == (domain.IdentityID{}) && result.err == nil {
			result.err = domain.ErrNotAuthenticated
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, result)))
	})
}

package authorizer

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/climblive/platform/backend/internal/utils"
	"github.com/go-errors/errors"
)

type contextKey struct{}

type authenticationResult struct {
	regcode  string
	username string
	err      error
}

type authorizerRepository interface {
	domain.Transactor

	GetCompetitorByCode(ctx context.Context, tx domain.Transaction, registrationCode string) (domain.Competitor, error)
	GetIdentityProfileByUsername(ctx context.Context, tx domain.Transaction, username string) (domain.IdentityProfile, error)
	StoreIdentityProfile(ctx context.Context, tx domain.Transaction, user domain.IdentityProfile) (domain.IdentityProfile, error)
	StoreOrganizer(ctx context.Context, tx domain.Transaction, organizer domain.Organizer) (domain.Organizer, error)
	AddIdentityToOrganizer(ctx context.Context, tx domain.Transaction, identityID domain.IdentityID, organizerID domain.OrganizerID) error
}

type Claims struct {
	Username   string `json:"username"`
	Expiration int64  `json:"exp"`
}

type JWTDecoder interface {
	Decode(jwt string) (Claims, error)
}

type Authorizer struct {
	repo           authorizerRepository
	regcodePattern *regexp.Regexp
	jwtDecoder     JWTDecoder
}

func NewAuthorizer(repo authorizerRepository, jwtDecoder JWTDecoder) *Authorizer {
	return &Authorizer{
		repo:           repo,
		regcodePattern: regexp.MustCompile(`^Regcode ([A-Za-z0-9]{8})$`),
		jwtDecoder:     jwtDecoder,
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
	case authenticationResult.username != "":
		return a.authorizeByUsername(ctx, authenticationResult.username, resourceOwnership)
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
		Regcode:  authenticationResult.regcode,
		Username: authenticationResult.username,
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

func (a *Authorizer) authorizeByUsername(ctx context.Context, username string, resourceOwnership domain.OwnershipData) (domain.AuthRole, error) {
	user, err := a.repo.GetIdentityProfileByUsername(ctx, nil, username)

	switch {
	case errors.Is(err, domain.ErrNotFound):
		err := a.createUser(ctx, username)
		if err != nil {
			return domain.NilRole, errors.Wrap(err, 0)
		}

		return domain.NilRole, domain.ErrNoOwnership
	case err != nil:
		return domain.NilRole, errors.Wrap(err, 0)
	}

	if user.Admin {
		return domain.AdminRole, nil
	}

	for _, organizer := range user.Organizers {
		if organizer.ID == resourceOwnership.OrganizerID {
			return domain.OrganizerRole, nil
		}
	}

	return domain.NilRole, domain.ErrNoOwnership
}

func (a *Authorizer) createUser(ctx context.Context, username string) error {
	if utf8.RuneCountInString(username) > 64 {
		return errors.Wrap(domain.ErrInvalidData, 0)
	}

	tx, err := a.repo.Begin()
	if err != nil {
		return errors.Wrap(err, 0)
	}

	runTransaction := func() error {
		const suffix = "'s organizer"
		name := utils.TruncateString(username, 32-len(suffix)) + suffix
		organizer, err := a.repo.StoreOrganizer(ctx, tx, domain.Organizer{
			ID:        0,
			Ownership: domain.OwnershipData{},
			Name:      name,
		})
		if err != nil {
			return errors.Wrap(err, 0)
		}

		user, err := a.repo.StoreIdentityProfile(ctx, tx, domain.IdentityProfile{
			ID:         domain.IdentityID{},
			Username:   username,
			Admin:      false,
			Organizers: nil,
		})
		if err != nil {
			return errors.Wrap(err, 0)
		}

		err = a.repo.AddIdentityToOrganizer(ctx, tx, user.ID, organizer.ID)
		if err != nil {
			return errors.Wrap(err, 0)
		}

		return nil
	}

	err = runTransaction()
	if err != nil {
		tx.Rollback()

		return errors.Wrap(err, 0)
	}

	err = tx.Commit()
	if err != nil {
		return errors.Wrap(err, 0)
	}

	return nil
}

func (a *Authorizer) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		nextCtx := r.Context()

		var bearer string
		var err error
		var claims Claims

		matches := a.regcodePattern.FindStringSubmatch(header)
		if matches != nil {
			nextCtx = context.WithValue(nextCtx, contextKey{}, authenticationResult{
				regcode:  matches[1],
				username: "",
				err:      nil,
			})
			goto Next
		}

		if n, err := fmt.Sscanf(header, "Bearer %s", &bearer); err != nil || n != 1 {
			goto Next
		}

		claims, err = a.jwtDecoder.Decode(bearer)
		nextCtx = context.WithValue(nextCtx, contextKey{}, authenticationResult{
			username: claims.Username,
			err:      err,
			regcode:  "",
		})

	Next:
		next.ServeHTTP(w, r.WithContext(nextCtx))
	})
}

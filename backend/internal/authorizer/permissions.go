package authorizer

import (
	"context"
	"time"

	"github.com/climblive/platform/backend/internal/domain"
	"github.com/go-errors/errors"
)

func (a *Authorizer) Authorize(ctx context.Context, permission domain.Permission, resource domain.Resource) error {
	if resource == nil {
		return errors.Wrap(domain.ErrNotAuthorized, 0)
	}
	scope := resource.Scope()
	if !domain.PermissionApplies(permission, scope) {
		return errors.Wrap(domain.ErrNotAuthorized, 0)
	}
	auth, err := a.GetAuthentication(ctx)
	if err != nil {
		return errors.Wrap(err, 0)
	}
	role, err := a.HasOwnership(ctx, scope.Ownership())
	if err != nil && !errors.Is(err, domain.ErrNoOwnership) {
		return errors.Wrap(err, 0)
	}
	if domain.RoleAllows(role, permission) {
		return nil
	}
	if domain.RoleAllows(domain.RegistrationGranterRole, permission) {
		allowed, lookupErr := a.repo.HasIdentityRegistrationGranter(
			ctx,
			nil,
			auth.Identity.ID,
			scope.CompetitionID(),
		)
		if lookupErr != nil {
			return errors.Wrap(lookupErr, 0)
		}
		if allowed && !scope.RegistrationDeadline().IsZero() &&
			time.Now().Before(scope.RegistrationDeadline()) {
			return nil
		}
	}
	if err != nil {
		return errors.Wrap(err, 0)
	}
	return errors.Errorf("%w: %w", domain.ErrNotAuthorized, domain.ErrInsufficientRole)
}

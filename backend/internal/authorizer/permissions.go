package authorizer

import (
	"context"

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
	if _, err := a.GetAuthentication(ctx); err != nil {
		return errors.Wrap(err, 0)
	}
	role, err := a.HasOwnership(ctx, scope.Ownership())
	if err != nil {
		return errors.Wrap(err, 0)
	}
	if !domain.RoleAllows(role, permission) {
		return errors.Errorf("%w: %w", domain.ErrNotAuthorized, domain.ErrInsufficientRole)
	}
	return nil
}

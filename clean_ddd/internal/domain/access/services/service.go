package service

import (
	"clean_ddd_module/internal/domain/access"
	permissions_dm "clean_ddd_module/internal/domain/permissions/domain_models"
	"clean_ddd_module/internal/domain/roles"
	"clean_ddd_module/internal/domain/users"
	uvo "clean_ddd_module/internal/domain/users/value_objects"
	"context"
)

// Service is the domain service that evaluates access rules.
type AccessService struct {
	usersRepo users.IUserRepository
	rolesRepo roles.RoleRepository
}

func NewAccessService(u users.IUserRepository, r roles.RoleRepository) *AccessService {
	return &AccessService{usersRepo: u, rolesRepo: r}
}

// Check verifies whether the user can perform the given permission.
func (s *AccessService) Check(ctx context.Context, userID uvo.UserID, perm permissions_dm.Permission) error {
	u, err := s.usersRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if u.GetStatus() != uvo.StatusActive {
		return access.ErrUserInactive
	}
	for _, role := range u.GetRoles() {
		r, err := s.rolesRepo.FindByID(ctx, role.ID())
		if err != nil {
			continue
		}
		if r.Has(perm) {
			return nil
		}
	}
	return access.ErrPermissionDenied
}

// EffectivePermissions returns the union of permissions from all user's roles.
func (s *AccessService) EffectivePermissions(ctx context.Context, userID uvo.UserID) ([]permissions_dm.Permission, error) {
	u, err := s.usersRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	seen := make(map[permissions_dm.Permission]struct{})
	for _, role := range u.GetRoles() {
		r, err := s.rolesRepo.FindByID(ctx, role.ID())
		if err != nil {
			continue
		}
		for _, p := range r.Permissions() {
			seen[p] = struct{}{}
		}
	}
	out := make([]permissions_dm.Permission, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	return out, nil
}

package domain_models

import (
	permissions_dm "clean_ddd_module/internal/domain/permissions/domain_models"
	rvo "clean_ddd_module/internal/domain/roles/value_objects"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Role struct {
	id          rvo.RoleID
	name        string
	permissions map[permissions_dm.Permission]struct{}
	createdAt   time.Time
}

func NewRole(id uuid.UUID, name string) (*Role, error) {
	if name == "" {
		return nil, errors.New("role name is required")
	}
	roleId, err := rvo.NewRoleId(id)
	if err != nil {
		return nil, err
	}
	return &Role{
		id:          *roleId,
		name:        name,
		permissions: make(map[permissions_dm.Permission]struct{}),
		createdAt:   time.Now(),
	}, nil
}

func (r *Role) ID() rvo.RoleID { return r.id }

func (r *Role) Name() string { return r.name }

func (r *Role) Grant(p permissions_dm.Permission) {
	r.permissions[p] = struct{}{}
}

func (r *Role) Revoke(p permissions_dm.Permission) {
	delete(r.permissions, p)
}

func (r *Role) Has(p permissions_dm.Permission) bool {
	_, ok := r.permissions[p]
	return ok
}

func (r *Role) Permissions() []permissions_dm.Permission {
	out := make([]permissions_dm.Permission, 0, len(r.permissions))
	for p := range r.permissions {
		out = append(out, p)
	}
	return out
}

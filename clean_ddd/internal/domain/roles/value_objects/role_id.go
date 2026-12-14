package value_objects

import (
	"fmt"
	"github.com/google/uuid"
)

type RoleID struct {
	value uuid.UUID
}

// NewRoleID is a convenience constructor,
// e.g. from HTTP requests or database rows.
func NewRoleId(id uuid.UUID) (*RoleID, error) {
	roleId := RoleID{value: id}
	if roleId.IsZero() {
		return nil, fmt.Errorf("invalid role id %q. roleId can't be empty", id)
	}
	return &roleId, nil
}

func (r RoleID) Value() uuid.UUID {
	return r.value
}

func (r RoleID) String() string {
	return r.value.String()
}

func (r RoleID) IsZero() bool {
	return r.value == uuid.Nil
}

func (r RoleID) Equal(other RoleID) bool {
	return r.value == other.value
}

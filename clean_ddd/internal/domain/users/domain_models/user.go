package domain_models

import (
	"clean_ddd_module/internal/domain/roles/domain_models"
	uvo "clean_ddd_module/internal/domain/users/value_objects"
	"clean_ddd_module/internal/pkg"
)

type User struct {
	pkg.AggregateRoot[uvo.UserID]
	name         string
	passwordHash string
	email        *uvo.Email
	phone        *uvo.Phone
	status       uvo.Status
	roles        []domain_models.Role
}

func NewUser(id uvo.UserID, name string, email *uvo.Email, phone *uvo.Phone, passwordHash string) (*User, error) {
	return &User{
		AggregateRoot: pkg.NewAggregateRoot(id),
		status:        uvo.StatusActive,
		name:          name,
		passwordHash:  passwordHash,
		email:         email,
		phone:         phone,
		roles:         []domain_models.Role{},
	}, nil
}

func (u *User) GetStatus() uvo.Status {
	return u.status
}

func (r *User) Email() *uvo.Email { return r.email }

func (r *User) Phone() *uvo.Phone { return r.phone }

func (u *User) Name() string { return u.name }

func (u *User) PasswordHash() string { return u.passwordHash }

func (u *User) GetRoles() []domain_models.Role {
	return u.roles
}

func (u *User) AddRole(r domain_models.Role) {
	u.roles = append(u.roles, r)
}

package users

import (
	"clean_ddd_module/internal/domain/users/domain_models"
	uvo "clean_ddd_module/internal/domain/users/value_objects"
	"context"
)

type IUserRepository interface {
	FindByID(ctx context.Context, id uvo.UserID) (*domain_models.User, error)
	FindByEmail(ctx context.Context, email uvo.Email) (*domain_models.User, error)
	FindByIdentifier(ctx context.Context, identifier uvo.Identifier) (*domain_models.User, error)
	Add(ctx context.Context, u *domain_models.User) error
}

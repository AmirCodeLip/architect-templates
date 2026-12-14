package commands

import (
	"context"
	"errors"
	"fmt"

	"clean_ddd_module/internal/application/users/commands"
	"clean_ddd_module/internal/domain/users"
	"clean_ddd_module/internal/domain/users/domain_models"
	uerrors "clean_ddd_module/internal/domain/users/errors"
	uvo "clean_ddd_module/internal/domain/users/value_objects"
)

type RegisterUserHandler struct {
	userRepo users.IUserRepository
	hasher   PasswordHasher
}

func NewRegisterUserHandler(
	userRepo users.IUserRepository,
	hasher PasswordHasher,
) *RegisterUserHandler {
	return &RegisterUserHandler{
		userRepo: userRepo,
		hasher:   hasher,
	}
}

// application/register_user_handler.go
func (h *RegisterUserHandler) Handle(
	ctx context.Context,
	cmd commands.RegisterUserCommand,
) (*uvo.UserID, error) {
	identifier, err := uvo.ParseIdentifier(cmd.Identifier)
	if err != nil {
		return nil, err
	}

	if _, err := h.userRepo.FindByIdentifier(ctx, identifier); err == nil {
		return nil, uerrors.ErrUserAlreadyRegistered
	} else if !errors.Is(err, uerrors.ErrUserNotFound) {
		return nil, fmt.Errorf("find by identifier: %w", err)
	}

	email, phone, err := uvo.GetIdentifier(identifier)
	if err != nil {
		return nil, fmt.Errorf("get identifier: %w", err)
	}

	passwordHash, err := h.hasher.Hash(cmd.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	id := uvo.GenerateUserID()
	user, err := domain_models.NewUser(id, cmd.Name, email, phone, passwordHash)
	if err != nil {
		return nil, fmt.Errorf("new user: %w", err)
	}

	if err := h.userRepo.Add(ctx, user); err != nil {
		return nil, fmt.Errorf("add user: %w", err)
	}

	return &id, nil
}

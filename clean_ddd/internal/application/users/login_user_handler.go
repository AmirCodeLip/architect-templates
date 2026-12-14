package commands

import (
	"context"
	"errors"
	"fmt"

	usercommands "clean_ddd_module/internal/application/users/commands"
	"clean_ddd_module/internal/application/users/responses"
	"clean_ddd_module/internal/domain/users"
	uerrors "clean_ddd_module/internal/domain/users/errors"
	uvo "clean_ddd_module/internal/domain/users/value_objects"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type LoginUserHandler struct {
	userRepo    users.IUserRepository
	hasher      PasswordHasher
	tokenIssuer TokenIssuer
}

func NewLoginUserHandler(
	userRepo users.IUserRepository,
	hasher PasswordHasher,
	tokenIssuer TokenIssuer,
) *LoginUserHandler {
	return &LoginUserHandler{
		userRepo:    userRepo,
		hasher:      hasher,
		tokenIssuer: tokenIssuer,
	}
}

func (h *LoginUserHandler) Handle(
	ctx context.Context,
	cmd usercommands.LoginUserCommand,
) (responses.LoginUserResponse, error) {
	identifier, err := uvo.ParseIdentifier(cmd.Identifier)
	if err != nil {
		return responses.LoginUserResponse{}, ErrInvalidCredentials
	}

	user, err := h.userRepo.FindByIdentifier(ctx, identifier)
	if errors.Is(err, uerrors.ErrUserNotFound) {
		return responses.LoginUserResponse{}, ErrInvalidCredentials
	}
	if err != nil {
		return responses.LoginUserResponse{}, fmt.Errorf("find user: %w", err)
	}

	valid, err := h.hasher.Verify(cmd.Password, user.PasswordHash())
	if err != nil {
		return responses.LoginUserResponse{}, fmt.Errorf("verify password: %w", err)
	}
	if !valid {
		return responses.LoginUserResponse{}, ErrInvalidCredentials
	}

	token, err := h.tokenIssuer.Issue(user.ID().String())
	if err != nil {
		return responses.LoginUserResponse{}, fmt.Errorf("issue token: %w", err)
	}

	return responses.LoginUserResponse{Token: token}, nil
}

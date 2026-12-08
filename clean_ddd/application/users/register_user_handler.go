package commands

import (
	"clean_ddd_module/pkg"
	"context"
	"errors"
	"fmt"
	"regexp"

	"clean_ddd_module/application/users/commands"
	"clean_ddd_module/domain/users"
	"clean_ddd_module/domain/users/domain_models"
	uerrors "clean_ddd_module/domain/users/errors"
	uvo "clean_ddd_module/domain/users/value_objects"
)

var (
	emailRegex = regexp.MustCompile(`^[A-Za-z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)+$`)
	phoneRegex = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)
)

// Handler
type RegisterUserHandler struct {
	userRepo users.UserRepository
	hasher   pkg.PasswordHasher
}

func NewRegisterUserHandler(
	userRepo users.UserRepository,
	hasher pkg.PasswordHasher,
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
	// 1. Domain parses the registration identifier (email or phone) — app layer stays dumb.
	identifier, err := uvo.ParseIdentifier(cmd.Identifier)
	if err != nil {
		return nil, err
	}

	// 2. Domain rule: registration identifier must be unique.
	if _, err := h.userRepo.FindByIdentifier(ctx, identifier); err == nil {
		return nil, uerrors.ErrUserAlreadyRegistered
	} else if !errors.Is(err, uerrors.ErrUserNotFound) {
		return nil, fmt.Errorf("find by identifier: %w", err)
	}

	// 4. Pasrse Identifier to get email or phone
	email, phone, err := uvo.GetIdentifier(identifier)

	// 3. Build aggregate — invariants validated in constructor/VOs.
	id := uvo.GenerateUserID()
	user, err := domain_models.NewUser(id, cmd.Name, email, phone)
	if err != nil {
		return nil, fmt.Errorf("new user: %w", err)
	}

	// 4. Persist — uniqueness enforced here too (unique constraint).
	if err := h.userRepo.Add(ctx, user); err != nil {
		// if errors.Is(err, repo.ErrUniqueViolation) {
		// 	return uuid.Nil, ErrUserAlreadyRegistered
		// }
		return nil, fmt.Errorf("add user: %w", err)
	}

	return &id, nil
}

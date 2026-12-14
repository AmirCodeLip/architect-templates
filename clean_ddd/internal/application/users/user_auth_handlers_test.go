package commands

import (
	"context"
	"errors"
	"testing"

	usercommands "clean_ddd_module/internal/application/users/commands"
	uerrors "clean_ddd_module/internal/domain/users/errors"
	uvo "clean_ddd_module/internal/domain/users/value_objects"
	"clean_ddd_module/internal/infrastructure/persistence/memory/users"
)

type testPasswordHasher struct{}

func (testPasswordHasher) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}

func (testPasswordHasher) Verify(password, storedHash string) (bool, error) {
	return storedHash == "hashed:"+password, nil
}

type testTokenIssuer struct{}

func (testTokenIssuer) Issue(userID string) (string, error) {
	return "token:" + userID, nil
}

func TestRegisterAndLoginUser(t *testing.T) {
	repo := users.NewMemoryUserRepo()
	hasher := testPasswordHasher{}
	register := NewRegisterUserHandler(repo, hasher)
	id, err := register.Handle(context.Background(), usercommands.RegisterUserCommand{
		Identifier: "person@example.com",
		Password:   "correct-password",
		Name:       "Person",
	})
	if err != nil {
		t.Fatal(err)
	}

	identifier, err := uvo.ParseIdentifier("person@example.com")
	if err != nil {
		t.Fatal(err)
	}
	user, err := repo.FindByIdentifier(context.Background(), identifier)
	if err != nil {
		t.Fatal(err)
	}
	if user.PasswordHash() != "hashed:correct-password" {
		t.Fatalf("password was not stored as a hash: %q", user.PasswordHash())
	}

	login := NewLoginUserHandler(repo, hasher, testTokenIssuer{})
	response, err := login.Handle(context.Background(), usercommands.LoginUserCommand{
		Identifier: "person@example.com",
		Password:   "correct-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Token != "token:"+id.String() {
		t.Fatalf("unexpected login token: %q", response.Token)
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	repo := users.NewMemoryUserRepo()
	register := NewRegisterUserHandler(repo, testPasswordHasher{})
	_, err := register.Handle(context.Background(), usercommands.RegisterUserCommand{
		Identifier: "person@example.com",
		Password:   "correct-password",
		Name:       "Person",
	})
	if err != nil {
		t.Fatal(err)
	}

	login := NewLoginUserHandler(repo, testPasswordHasher{}, testTokenIssuer{})
	for _, cmd := range []usercommands.LoginUserCommand{
		{Identifier: "person@example.com", Password: "wrong-password"},
		{Identifier: "missing@example.com", Password: "correct-password"},
	} {
		if _, err := login.Handle(context.Background(), cmd); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("expected invalid credentials for %q, got %v", cmd.Identifier, err)
		}
	}
}

func TestRegisterRejectsDuplicateIdentifier(t *testing.T) {
	register := NewRegisterUserHandler(users.NewMemoryUserRepo(), testPasswordHasher{})
	cmd := usercommands.RegisterUserCommand{
		Identifier: "person@example.com",
		Password:   "correct-password",
		Name:       "Person",
	}
	if _, err := register.Handle(context.Background(), cmd); err != nil {
		t.Fatal(err)
	}
	if _, err := register.Handle(context.Background(), cmd); !errors.Is(err, uerrors.ErrUserAlreadyRegistered) {
		t.Fatalf("expected duplicate-user error, got %v", err)
	}
}

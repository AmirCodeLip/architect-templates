package users

import "errors"

var (
	ErrUserNotFound          = errors.New("user not found")
	ErrUserAlreadyRegistered = errors.New("user already registered")
	ErrInvalidIdentifier     = errors.New("invalid identifier")
	ErrInvalidEmailFormat    = errors.New("invalid email format")
	ErrUserAlreadyExists     = errors.New("user already exists")
	ErrUnsupportedIdentifier = errors.New("unsupported identifier type")
)

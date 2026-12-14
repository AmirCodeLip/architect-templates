package access

import "errors"

var (
	ErrUserInactive     = errors.New("user is not active")
	ErrPermissionDenied = errors.New("permission denied")
)

package value_objects

import (
	uerrors "clean_ddd_module/internal/domain/users/errors"
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type Email struct {
	value string
}

func NewEmail(value string) (Email, error) {
	value = strings.TrimSpace(strings.ToLower(value))
	if !emailRegex.MatchString(value) {
		return Email{}, uerrors.ErrInvalidEmailFormat
	}
	return Email{value: value}, nil
}

func (e Email) String() string { return e.value }

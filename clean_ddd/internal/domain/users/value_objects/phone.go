package value_objects

import (
	uerrors "clean_ddd_module/internal/domain/users/errors"
	"regexp"
	"strings"
)

var phoneRegex = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)

type Phone struct {
	value string
}

func NewPhone(value string) (Phone, error) {
	value = strings.TrimSpace(value)
	if !phoneRegex.MatchString(value) {
		return Phone{}, uerrors.ErrInvalidPhoneFormat
	}
	return Phone{value: value}, nil
}

func (e Phone) String() string { return e.value }

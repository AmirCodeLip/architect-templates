package value_objects

import (
	uerrors "clean_ddd_module/internal/domain/users/errors"
	"errors"
)

type Identifier interface {
	isIdentifier()
}

var ErrInvalidUsername = errors.New("invalid username")

type EmailIdentifier struct{ Email Email }

type PhoneIdentifier struct{ Phone Phone }

func (EmailIdentifier) isIdentifier() {}

func (PhoneIdentifier) isIdentifier() {}

func ParseIdentifier(s string) (Identifier, error) {
	if e, err := NewEmail(s); err == nil {
		return EmailIdentifier{Email: e}, nil
	}
	if p, err := NewPhone(s); err == nil {
		return PhoneIdentifier{Phone: p}, nil
	}
	return nil, ErrInvalidUsername
}

func GetIdentifier(identifier Identifier) (*Email, *Phone, error) {
	switch id := identifier.(type) {
	case EmailIdentifier:
		return &id.Email, nil, nil
	case *EmailIdentifier:
		return &id.Email, nil, nil
	case PhoneIdentifier:
		return nil, &id.Phone, nil
	case *PhoneIdentifier:
		return nil, &id.Phone, nil

	default:
		return nil, nil, uerrors.ErrUnsupportedIdentifier
	}
}

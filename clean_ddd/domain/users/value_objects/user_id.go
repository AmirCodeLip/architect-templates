package value_objects

import (
	"errors"

	"github.com/google/uuid"
)

type UserID struct {
	value string
}

func NewUserID(value string) (UserID, error) {
	if _, err := uuid.Parse(value); err != nil {
		return UserID{}, errors.New("invalid user id")
	}
	return UserID{value: value}, nil
}

func GenerateUserID() UserID {
	return UserID{value: uuid.NewString()}
}

func (id UserID) String() string           { return id.value }
func (id UserID) Equals(other UserID) bool { return id.value == other.value }

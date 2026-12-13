package value_objects

import (
	"errors"

	"github.com/google/uuid"
)

type ProductID struct {
	value string
}

func NewProductID(value string) (ProductID, error) {
	if _, err := uuid.Parse(value); err != nil {
		return ProductID{}, errors.New("invalid product id")
	}
	return ProductID{value: value}, nil
}

func GenerateProductID() ProductID {
	return ProductID{value: uuid.NewString()}
}

func (id ProductID) String() string              { return id.value }
func (id ProductID) Equals(other ProductID) bool { return id.value == other.value }

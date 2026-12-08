package value_objects

type Phone struct {
	value string
}

func NewPhone(value string) (Phone, error) {
	return Phone{value: value}, nil
}

func (e Phone) String() string { return e.value }

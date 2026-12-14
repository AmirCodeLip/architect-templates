package value_objects_test

import (
	"testing"

	uerrors "clean_ddd_module/internal/domain/users/errors"
	"clean_ddd_module/internal/domain/users/value_objects"
)

func TestNewPhoneRequiresE164Format(t *testing.T) {
	phone, err := value_objects.NewPhone(" +14155552671 ")
	if err != nil {
		t.Fatal(err)
	}
	if phone.String() != "+14155552671" {
		t.Fatalf("unexpected normalized phone: %q", phone.String())
	}

	for _, invalid := range []string{"4155552671", "+0123456", "+1", "+1234567890123456"} {
		if _, err := value_objects.NewPhone(invalid); err == nil {
			t.Errorf("expected invalid phone %q to be rejected", invalid)
		} else if err != uerrors.ErrInvalidPhoneFormat {
			t.Errorf("unexpected error for %q: %v", invalid, err)
		}
	}
}

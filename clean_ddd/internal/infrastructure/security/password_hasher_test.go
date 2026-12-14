package security_test

import (
	commands "clean_ddd_module/internal/application/users"
	"clean_ddd_module/internal/infrastructure/security"
	"fmt"
	"testing"
)

var _ commands.PasswordHasher = (*security.HMACPasswordHasher)(nil)

func ExampleHMACPasswordHasher() {
	hasher, err := security.NewHMACPasswordHasher("example-secret")
	if err != nil {
		panic(err)
	}
	hash, err := hasher.Hash("example-password")
	if err != nil {
		panic(err)
	}
	match, err := hasher.Verify("example-password", hash)
	if err != nil {
		panic(err)
	}
	fmt.Println(match)
	match, err = hasher.Verify("wrong-password", hash)
	if err != nil {
		panic(err)
	}
	fmt.Println(match)
	// Output:
	// true
	// false
}

func TestPasswordHasherRejectsInvalidInput(t *testing.T) {
	if _, err := security.NewHMACPasswordHasher(""); err == nil {
		t.Fatal("expected empty secret error")
	}
	hasher, err := security.NewHMACPasswordHasher("example-secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hasher.Hash(""); err == nil {
		t.Fatal("expected empty password error")
	}
	for _, hash := range []string{"invalid", "!$YQ", "YQ$!"} {
		if _, err := hasher.Verify("password", hash); err == nil {
			t.Errorf("expected malformed hash error for %q", hash)
		}
	}
}

package commands

// PasswordHasher provides password hashing and verification for use cases.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, storedHash string) (bool, error)
}

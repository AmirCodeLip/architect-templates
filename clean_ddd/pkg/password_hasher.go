package pkg

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// PasswordHasher defines the interface for hashing passwords
type PasswordHasher interface {
	Hash(password string) (string, error)
}

// HMACPasswordHasher implements PasswordHasher using HMAC-SHA256 with a secret key
type HMACPasswordHasher struct {
	secretKey []byte
	saltSize  int
}

// NewHMACPasswordHasher creates a new hasher with the given secret key
func NewHMACPasswordHasher(secretKey string) (*HMACPasswordHasher, error) {
	if len(secretKey) == 0 {
		return nil, errors.New("secret key must not be empty")
	}
	return &HMACPasswordHasher{
		secretKey: []byte(secretKey),
		saltSize:  16,
	}, nil
}

// Hash generates a salted HMAC-SHA256 hash of the password.
// The returned format is: base64(salt) + "$" + base64(hmac)
func (h *HMACPasswordHasher) Hash(password string) (string, error) {
	if password == "" {
		return "", errors.New("password must not be empty")
	}

	// Generate a random salt
	salt := make([]byte, h.saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	// Compute HMAC-SHA256 over salt + password
	mac := hmac.New(sha256.New, h.secretKey)
	mac.Write(salt)
	mac.Write([]byte(password))
	hash := mac.Sum(nil)

	// Encode both salt and hash
	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return encodedSalt + "$" + encodedHash, nil
}

// Verify compares a plaintext password against a stored hash in constant time
func (h *HMACPasswordHasher) Verify(password, storedHash string) (bool, error) {
	parts := strings.SplitN(storedHash, "$", 2)
	if len(parts) != 2 {
		return false, errors.New("invalid hash format")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil {
		return false, fmt.Errorf("invalid salt encoding: %w", err)
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return false, fmt.Errorf("invalid hash encoding: %w", err)
	}

	// Recompute HMAC with the same salt
	mac := hmac.New(sha256.New, h.secretKey)
	mac.Write(salt)
	mac.Write([]byte(password))
	computedHash := mac.Sum(nil)

	// Constant-time comparison to prevent timing attacks
	return subtle.ConstantTimeCompare(computedHash, expectedHash) == 1, nil
}

// Example usage
func main() {
	hasher, err := NewHMACPasswordHasher("my-super-secret-key")
	if err != nil {
		panic(err)
	}

	hashed, err := hasher.Hash("user-password-123")
	if err != nil {
		panic(err)
	}
	fmt.Println("Hashed:", hashed)

	ok, err := hasher.Verify("user-password-123", hashed)
	if err != nil {
		panic(err)
	}
	fmt.Println("Correct password:", ok) // true

	ok, _ = hasher.Verify("wrong-password", hashed)
	fmt.Println("Wrong password:", ok) // false
}

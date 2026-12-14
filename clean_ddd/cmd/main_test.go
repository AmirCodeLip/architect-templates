package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "PASSWORD_HASH_SECRET: \"password-hash-secret-with-at-least-32-bytes\"\n" +
		"JWT_SECRET: \"jwt-secret-with-at-least-32-bytes-for-testing\"\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	config, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if config.PasswordHashSecret != "password-hash-secret-with-at-least-32-bytes" {
		t.Errorf("PasswordHashSecret = %q", config.PasswordHashSecret)
	}
	if config.JWTSecret != "jwt-secret-with-at-least-32-bytes-for-testing" {
		t.Errorf("JWTSecret = %q", config.JWTSecret)
	}
}

func TestLoadConfigRequiresSecretsOfAtLeast32Bytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := "PASSWORD_HASH_SECRET: \"too-short\"\n" +
		"JWT_SECRET: \"jwt-secret-with-at-least-32-bytes-for-testing\"\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := loadConfig(path)
	if err == nil || !strings.Contains(err.Error(), "PASSWORD_HASH_SECRET must be at least 32 bytes") {
		t.Fatalf("loadConfig() error = %v, want password secret length error", err)
	}
}

package security_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"clean_ddd_module/internal/infrastructure/security"
)

func TestJWTTokenIssuerSignsExpiringUserToken(t *testing.T) {
	secret := strings.Repeat("s", 32)
	issuer, err := security.NewJWTTokenIssuer(secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	token, err := issuer.Issue("user-123")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("expected three JWT parts, got %d", len(parts))
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatal(err)
	}
	var header map[string]string
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		t.Fatal(err)
	}
	if header["alg"] != "HS256" || header["typ"] != "JWT" {
		t.Fatalf("unexpected JWT header: %#v", header)
	}

	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var claims struct {
		Subject   string `json:"sub"`
		IssuedAt  int64  `json:"iat"`
		ExpiresAt int64  `json:"exp"`
	}
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "user-123" || claims.ExpiresAt <= claims.IssuedAt {
		t.Fatalf("unexpected JWT claims: %#v", claims)
	}

	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	expectedSignature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[2]), []byte(expectedSignature)) {
		t.Fatal("JWT signature does not match")
	}
}

func TestNewJWTTokenIssuerRejectsWeakConfiguration(t *testing.T) {
	if _, err := security.NewJWTTokenIssuer("short", time.Minute); err == nil {
		t.Fatal("expected short secret to be rejected")
	}
	if _, err := security.NewJWTTokenIssuer(strings.Repeat("s", 32), 0); err == nil {
		t.Fatal("expected non-positive lifetime to be rejected")
	}
}

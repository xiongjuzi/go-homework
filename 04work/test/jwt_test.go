package test

import (
	"testing"
	"time"

	"04work/utils"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateToken(t *testing.T) {
	secret := []byte("test-secret")
	token, err := utils.GenerateToken(secret, 1, "alice")
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

func TestParseToken(t *testing.T) {
	secret := []byte("test-secret")
	token, err := utils.GenerateToken(secret, 42, "bob")
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	claims, err := utils.ParseToken(token, secret)
	if err != nil {
		t.Fatalf("ParseToken returned error: %v", err)
	}
	if claims.UserID != 42 {
		t.Errorf("expected UserID 42, got %d", claims.UserID)
	}
	if claims.Username != "bob" {
		t.Errorf("expected Username bob, got %s", claims.Username)
	}
}

func TestParseToken_WrongSecret(t *testing.T) {
	token, err := utils.GenerateToken([]byte("secret-a"), 1, "alice")
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}
	if _, err := utils.ParseToken(token, []byte("secret-b")); err == nil {
		t.Fatal("expected error when using wrong secret")
	}
}

func TestParseToken_InvalidToken(t *testing.T) {
	if _, err := utils.ParseToken("not-a-valid-token", []byte("secret")); err == nil {
		t.Fatal("expected error for invalid token")
	}
}

func TestParseToken_ExpiredToken(t *testing.T) {
	secret := []byte("secret")
	claims := utils.Claims{
		UserID:   1,
		Username: "alice",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(secret)
	if err != nil {
		t.Fatalf("SignedString returned error: %v", err)
	}

	if _, err := utils.ParseToken(signed, secret); err == nil {
		t.Fatal("expected error for expired token")
	}
}

package test

import (
	"net/http"
	"testing"
)

func TestRegisterAndLogin(t *testing.T) {
	r := setupRouter(t)
	token := registerAndLogin(t, r, "alice")
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

func TestRegister_ValidationError(t *testing.T) {
	r := setupRouter(t)

	w := doJSON(r, http.MethodPost, "/api/v1/users/register", "",
		`{"username":"a","email":"bad","password":"1"}`)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", w.Code, w.Body.String())
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	r := setupRouter(t)

	doJSON(r, http.MethodPost, "/api/v1/users/register", "",
		`{"username":"bob","email":"bob@example.com","password":"123456"}`)
	w := doJSON(r, http.MethodPost, "/api/v1/users/login", "",
		`{"username":"bob","password":"wrong"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", w.Code, w.Body.String())
	}
}

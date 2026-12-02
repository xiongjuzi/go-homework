package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"04work/middleware"
	"04work/utils"

	"github.com/gin-gonic/gin"
)

func setupAuthRouter(secret []byte) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", middleware.Auth(secret), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return r
}

func TestAuth_NoHeader(t *testing.T) {
	r := setupAuthRouter([]byte("secret"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAuth_ValidToken(t *testing.T) {
	secret := []byte("secret")
	token, err := utils.GenerateToken(secret, 7, "alice")
	if err != nil {
		t.Fatalf("GenerateToken error: %v", err)
	}

	r := setupAuthRouter(secret)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	// 当前实现直接携带 token 本身，不带 Bearer 前缀
	req.Header.Set("Authorization", token)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAuth_InvalidToken(t *testing.T) {
	r := setupAuthRouter([]byte("secret"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "invalid.token.here")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAuth_WrongSecret(t *testing.T) {
	token, err := utils.GenerateToken([]byte("other-secret"), 1, "alice")
	if err != nil {
		t.Fatalf("GenerateToken error: %v", err)
	}

	r := setupAuthRouter([]byte("secret"))
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", token)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

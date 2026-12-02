package test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"04work/utils"

	"github.com/gin-gonic/gin"
)

func TestAppError_Error(t *testing.T) {
	e := utils.NewAppError(409, "conflict")
	if e.Error() != "conflict" {
		t.Errorf("expected 'conflict', got %q", e.Error())
	}

	e2 := utils.NewAppError(500, "internal")
	e2.Err = errors.New("boom")
	if e2.Error() != "internal: boom" {
		t.Errorf("expected 'internal: boom', got %q", e2.Error())
	}
}

func TestHandleError_AppError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", func(c *gin.Context) {
		utils.HandleError(c, utils.NewAppError(409, "Username already exists"))
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	r.ServeHTTP(w, req)

	if w.Code != 409 {
		t.Fatalf("expected 409, got %d", w.Code)
	}
}

func TestHandleError_UnknownError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", func(c *gin.Context) {
		utils.HandleError(c, errors.New("boom"))
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

package test

import (
	"fmt"
	"net/http"
	"testing"
)

func TestPostLifecycle(t *testing.T) {
	r := setupRouter(t)
	token := registerAndLogin(t, r, "alice")

	// 创建文章
	w := doJSON(r, http.MethodPost, "/web/api/post/create", token,
		`{"title":"测试文章","content":"这是内容"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("create: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	id := extractID(t, w)

	// 分页查询
	w = doJSON(r, http.MethodPost, "/web/api/post/queryPage", token,
		`{"pages":1,"size":10}`)
	if w.Code != http.StatusOK {
		t.Fatalf("queryPage: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 更新文章
	w = doJSON(r, http.MethodPost, "/web/api/post/update", token,
		fmt.Sprintf(`{"id":%d,"title":"新的标题","content":"新的内容"}`, id))
	if w.Code != http.StatusOK {
		t.Fatalf("update: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 删除文章（表单参数 postID）
	w = doForm(r, http.MethodPost, "/web/api/post/delete", token,
		fmt.Sprintf("postID=%d", id))
	if w.Code != http.StatusOK {
		t.Fatalf("delete: expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPost_Unauthorized(t *testing.T) {
	r := setupRouter(t)

	w := doJSON(r, http.MethodPost, "/web/api/post/create", "",
		`{"title":"xxx","content":"yyy"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", w.Code, w.Body.String())
	}
}

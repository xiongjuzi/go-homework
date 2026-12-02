package test

import (
	"fmt"
	"net/http"
	"testing"
)

func TestCommentLifecycle(t *testing.T) {
	r := setupRouter(t)
	token := registerAndLogin(t, r, "alice")

	// 先创建一篇文章
	w := doJSON(r, http.MethodPost, "/web/api/post/create", token,
		`{"title":"有评论的文章","content":"内容"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("create post: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	postID := extractID(t, w)

	// 创建评论
	w = doJSON(r, http.MethodPost, "/web/api/comm/create", token,
		fmt.Sprintf(`{"content":"好文章","postID":%d}`, postID))
	if w.Code != http.StatusOK {
		t.Fatalf("create comment: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// 按文章查询评论列表（表单参数 postID）
	w = doForm(r, http.MethodPost, "/web/api/comm/queryList", token,
		fmt.Sprintf("postID=%d", postID))
	if w.Code != http.StatusOK {
		t.Fatalf("queryList: expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestComment_Unauthorized(t *testing.T) {
	r := setupRouter(t)

	w := doJSON(r, http.MethodPost, "/web/api/comm/create", "",
		`{"content":"x","postID":1}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", w.Code, w.Body.String())
	}
}

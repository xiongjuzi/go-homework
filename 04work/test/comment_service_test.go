package test

import (
	"testing"

	"04work/model"
	"04work/services"
)

func TestCommentService_CreateAndQuery(t *testing.T) {
	db := newTestDB(t)
	us := services.NewUserService(db)
	ps := services.NewPostService(db)
	cs := services.NewCommentService(db)

	u := createTestUser(t, us, "alice", "alice@example.com")
	p, _ := ps.CreatePost(&model.CreatePostRequest{Title: "文章", Content: "内容", UserID: int(u.ID)})

	// 创建评论
	c, err := cs.CreateComment(&model.CreateCommentRequest{Content: "写得好", PostID: p.ID, UserID: int(u.ID)})
	if err != nil {
		t.Fatalf("CreateComment error: %v", err)
	}
	if c.ID == 0 {
		t.Error("expected non-zero comment ID")
	}

	// 按文章查询评论
	list, err := cs.QueryCommentsByPostId(int(p.ID))
	if err != nil {
		t.Fatalf("QueryCommentsByPostId error: %v", err)
	}
	if len(*list) != 1 {
		t.Errorf("expected 1 comment, got %d", len(*list))
	}

	// 查询不存在文章的评论，应为空列表
	empty, err := cs.QueryCommentsByPostId(99999)
	if err != nil {
		t.Fatalf("QueryCommentsByPostId error: %v", err)
	}
	if len(*empty) != 0 {
		t.Errorf("expected empty list, got %d", len(*empty))
	}
}

package test

import (
	"testing"

	"04work/model"
	"04work/services"
)

func TestPostService_CRUD(t *testing.T) {
	db := newTestDB(t)
	us := services.NewUserService(db)
	ps := services.NewPostService(db)
	u := createTestUser(t, us, "alice", "alice@example.com")

	// 创建
	post, err := ps.CreatePost(&model.CreatePostRequest{Title: "标题一", Content: "内容一", UserID: int(u.ID)})
	if err != nil {
		t.Fatalf("CreatePost error: %v", err)
	}
	if post.ID == 0 {
		t.Error("expected non-zero post ID")
	}

	// 按 ID 查询
	got, err := ps.QueryPostByPostId(int(post.ID))
	if err != nil {
		t.Fatalf("QueryPostByPostId error: %v", err)
	}
	if got.Title != "标题一" {
		t.Errorf("expected 标题一, got %s", got.Title)
	}

	// 更新
	if _, err := ps.UpdatePost(&model.UpdatePostRequest{ID: post.ID, Title: "新标题", Content: "新内容"}); err != nil {
		t.Fatalf("UpdatePost error: %v", err)
	}

	// 分页查询
	page, err := ps.QueryPostsPage(&model.QueryPageRequest{Pages: 1, Size: 10})
	if err != nil {
		t.Fatalf("QueryPostsPage error: %v", err)
	}
	if page.Total != 1 {
		t.Errorf("expected total 1, got %d", page.Total)
	}

	// 删除
	if err := ps.DeleteByPostId(int(post.ID)); err != nil {
		t.Fatalf("DeleteByPostId error: %v", err)
	}
	// 删除后再查应报错
	if _, err := ps.QueryPostByPostId(int(post.ID)); err == nil {
		t.Error("期望删除后查询返回错误")
	}
}

func TestPostService_CreatePost_DuplicateTitle(t *testing.T) {
	db := newTestDB(t)
	us := services.NewUserService(db)
	ps := services.NewPostService(db)
	u := createTestUser(t, us, "bob", "bob@example.com")

	ps.CreatePost(&model.CreatePostRequest{Title: "重复标题", Content: "内容", UserID: int(u.ID)})
	if _, err := ps.CreatePost(&model.CreatePostRequest{Title: "重复标题", Content: "其他", UserID: int(u.ID)}); err == nil {
		t.Fatal("期望返回标题已存在错误")
	}
}

func TestPostService_QueryPostsPage_Pagination(t *testing.T) {
	db := newTestDB(t)
	us := services.NewUserService(db)
	ps := services.NewPostService(db)
	u := createTestUser(t, us, "carol", "carol@example.com")

	// 创建 3 篇文章
	for i := 0; i < 3; i++ {
		ps.CreatePost(&model.CreatePostRequest{Title: "文章" + string(rune('A'+i)), Content: "内容", UserID: int(u.ID)})
	}

	// 每页 2 条，第一页应有 2 条
	page1, err := ps.QueryPostsPage(&model.QueryPageRequest{Pages: 1, Size: 2})
	if err != nil {
		t.Fatalf("QueryPostsPage error: %v", err)
	}
	if page1.Total != 3 {
		t.Errorf("expected total 3, got %d", page1.Total)
	}
	if posts, ok := page1.Data.([]model.Post); !ok || len(posts) != 2 {
		t.Errorf("expected 2 posts on page 1, got %v", page1.Data)
	}
}

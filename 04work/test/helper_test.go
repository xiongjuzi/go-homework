package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"04work/handlers"
	"04work/middleware"
	"04work/model"
	"04work/services"
	"04work/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	testDBName  = "04work_test"
	testDSNRoot = "root:123456@tcp(localhost:3307)/?charset=utf8mb4&parseTime=True&loc=Local"
	testDSN     = "root:123456@tcp(localhost:3307)/04work_test?charset=utf8mb4&parseTime=True&loc=Local"
	testSecret  = "test-secret"
)

// newTestDB 连接 MySQL，创建独立的测试库并重建表，避免污染真实数据。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	root, err := gorm.Open(mysql.Open(testDSNRoot), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Skipf("MySQL 不可用，跳过集成测试: %v", err)
	}
	if err := root.Exec("CREATE DATABASE IF NOT EXISTS " + testDBName + " DEFAULT CHARACTER SET utf8mb4").Error; err != nil {
		t.Fatalf("创建测试数据库失败: %v", err)
	}

	db, err := gorm.Open(mysql.Open(testDSN), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("连接测试数据库失败: %v", err)
	}

	// 关闭外键检查后重建表，保证测试之间相互独立
	db.Exec("SET FOREIGN_KEY_CHECKS = 0")
	if err := db.Migrator().DropTable(&model.Comment{}, &model.Post{}, &model.User{}); err != nil {
		t.Fatalf("清理测试表失败: %v", err)
	}
	db.Exec("SET FOREIGN_KEY_CHECKS = 1")
	if err := db.AutoMigrate(&model.User{}, &model.Post{}, &model.Comment{}); err != nil {
		t.Fatalf("自动迁移失败: %v", err)
	}
	return db
}

// createTestUser 创建测试用户，供各 service 测试复用。
func createTestUser(t *testing.T, s *services.UserService, name, email string) *model.User {
	t.Helper()
	u, err := s.CreateUser(model.CreateUserRequest{Username: name, Email: email, Password: "123456"})
	if err != nil {
		t.Fatalf("创建测试用户失败: %v", err)
	}
	return u
}

// setupRouter 构建与 main.go 一致的路由，并初始化独立的测试数据库。
func setupRouter(t *testing.T) *gin.Engine {
	t.Helper()
	db := newTestDB(t)

	userService := services.NewUserService(db)
	postService := services.NewPostService(db)
	commentService := services.NewCommentService(db)
	userHandler := handlers.NewUserHandler(userService, []byte(testSecret))
	postHandler := handlers.NewPostHandler(postService)
	commentHandler := handlers.NewCommentHandler(commentService)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/v1/users/register", userHandler.Register)
	r.POST("/api/v1/users/login", userHandler.Login)

	protected := r.Group("/web/api")
	protected.Use(middleware.Auth([]byte(testSecret)))
	protected.POST("/post/create", postHandler.CreatePost)
	protected.POST("/post/queryPage", postHandler.QueryPage)
	protected.GET("/post/queryById", postHandler.QueryById)
	protected.POST("/post/update", postHandler.UpdatePost)
	protected.POST("/post/delete", postHandler.DeletePost)
	protected.POST("/comm/create", commentHandler.CreateComment)
	protected.POST("/comm/queryList", commentHandler.QueryCommentsByPostId)

	return r
}

// doJSON 发送 JSON 请求。
func doJSON(r *gin.Engine, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// doForm 发送表单请求（用于使用 c.PostForm 的接口）。
func doForm(r *gin.Engine, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// registerAndLogin 注册并登录，返回 JWT token。
func registerAndLogin(t *testing.T, r *gin.Engine, username string) string {
	t.Helper()
	doJSON(r, http.MethodPost, "/api/v1/users/register", "",
		fmt.Sprintf(`{"username":%q,"email":%q,"password":"123456"}`, username, username+"@example.com"))
	w := doJSON(r, http.MethodPost, "/api/v1/users/login", "",
		fmt.Sprintf(`{"username":%q,"password":"123456"}`, username))
	if w.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", w.Code, w.Body.String())
	}
	var resp utils.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected data type: %T", resp.Data)
	}
	token, _ := data["token"].(string)
	if token == "" {
		t.Fatal("登录响应缺少 token")
	}
	return token
}

// extractID 从成功响应中提取资源 id。
func extractID(t *testing.T, w *httptest.ResponseRecorder) int {
	t.Helper()
	var resp utils.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected data type: %T", resp.Data)
	}
	id, ok := data["id"].(float64)
	if !ok {
		t.Fatalf("响应中缺少 id 字段: %v", resp.Data)
	}
	return int(id)
}

package test

import (
	"testing"

	"04work/model"
	"04work/services"
)

func TestUserService_CreateUser(t *testing.T) {
	db := newTestDB(t)
	s := services.NewUserService(db)

	user, err := s.CreateUser(model.CreateUserRequest{
		Username: "alice",
		Email:    "alice@example.com",
		Password: "123456",
	})
	if err != nil {
		t.Fatalf("CreateUser error: %v", err)
	}
	if user.ID == 0 {
		t.Error("expected non-zero user ID")
	}
	// 密码应被 bcrypt 加密存储，不能明文落库
	if user.Password == "123456" {
		t.Error("密码应以 bcrypt 加密形式存储")
	}
}

func TestUserService_CreateUser_DuplicateUsername(t *testing.T) {
	db := newTestDB(t)
	s := services.NewUserService(db)

	s.CreateUser(model.CreateUserRequest{Username: "alice", Email: "a@example.com", Password: "123456"})
	_, err := s.CreateUser(model.CreateUserRequest{Username: "alice", Email: "b@example.com", Password: "123456"})
	if err == nil {
		t.Fatal("期望返回用户名已存在错误")
	}
}

func TestUserService_CreateUser_DuplicateEmail(t *testing.T) {
	db := newTestDB(t)
	s := services.NewUserService(db)

	s.CreateUser(model.CreateUserRequest{Username: "alice", Email: "dup@example.com", Password: "123456"})
	_, err := s.CreateUser(model.CreateUserRequest{Username: "bob", Email: "dup@example.com", Password: "123456"})
	if err == nil {
		t.Fatal("期望返回邮箱已存在错误")
	}
}

func TestUserService_Authenticate(t *testing.T) {
	db := newTestDB(t)
	s := services.NewUserService(db)
	s.CreateUser(model.CreateUserRequest{Username: "bob", Email: "bob@example.com", Password: "secret123"})

	user, err := s.Authenticate("bob", "secret123")
	if err != nil {
		t.Fatalf("Authenticate error: %v", err)
	}
	if user.Username != "bob" {
		t.Errorf("expected bob, got %s", user.Username)
	}

	// 错误密码
	if _, err := s.Authenticate("bob", "wrong"); err == nil {
		t.Fatal("期望错误密码返回错误")
	}

	// 不存在的用户
	if _, err := s.Authenticate("nobody", "secret123"); err == nil {
		t.Fatal("期望不存在的用户返回错误")
	}
}

func TestUserService_FindUserById(t *testing.T) {
	db := newTestDB(t)
	s := services.NewUserService(db)
	u, _ := s.CreateUser(model.CreateUserRequest{Username: "carol", Email: "carol@example.com", Password: "123456"})

	found, err := s.FindUserById(int(u.ID))
	if err != nil {
		t.Fatalf("FindUserById error: %v", err)
	}
	if found.Username != "carol" {
		t.Errorf("expected carol, got %s", found.Username)
	}
}

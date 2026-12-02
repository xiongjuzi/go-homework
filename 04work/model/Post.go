package model

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	gorm.Model
	Title   string `gorm:"not null"`
	Content string `gorm:"not null"`
	UserID  int
	User    User
}

type CreatePostRequest struct {
	Title   string `json:"title" binding:"required,min=3,max=20"`
	Content string `json:"content" binding:"required,max=2000"`
	UserID  int    `json:"userID"`
}

type UpdatePostRequest struct {
	ID      uint   `json:"id" binding:"required"`
	Title   string `json:"title" binding:"required,min=3,max=20"`
	Content string `json:"content" binding:"required,max=2000"`
	UserID  int    `json:"userID"`
}

type QueryPageRequest struct {
	Pages int `json:"pages" binding:"required"`
	Size  int `json:"size" binding:"required"`
}

type PostResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	UserId    int       `json:"userID"`
	CreatedAt time.Time `json:"created_at"`
}

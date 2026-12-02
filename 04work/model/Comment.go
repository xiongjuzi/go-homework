package model

import (
	"time"

	"gorm.io/gorm"
)

type Comment struct {
	gorm.Model
	Content string `gorm:"not null"`
	UserID  int
	User    User
	PostID  uint
	Post    Post
}

type CreateCommentRequest struct {
	Content string `json:"content" binding:"required"`
	UserID  int
	PostID  uint `json:"postID" binding:"required"`
}

type CommentResponse struct {
	ID        uint      `json:"id"`
	Content   string    `json:"content"`
	UserId    int       `json:"userID"`
	CreatedAt time.Time `json:"created_at"`
}

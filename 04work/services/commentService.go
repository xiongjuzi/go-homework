package services

import (
	"04work/model"

	"gorm.io/gorm"
)

type CommentService struct {
	db *gorm.DB
}

func NewCommentService(db *gorm.DB) *CommentService {
	return &CommentService{db: db}
}

// 创建评论
func (s *CommentService) CreateComment(req *model.CreateCommentRequest) (*model.Comment, error) {
	// 创建用户
	comment := model.Comment{
		Content: req.Content,
		PostID:  req.PostID,
		UserID:  req.UserID,
	}
	if err := s.db.Create(&comment).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

// 查询文章所有评论
func (s *CommentService) QueryCommentsByPostId(postId int) (*[]model.Comment, error) {
	comments := []model.Comment{}
	if err := s.db.Where("post_id = ?", postId).Find(&comments).Error; err != nil {
		return nil, err
	}
	return &comments, nil
}

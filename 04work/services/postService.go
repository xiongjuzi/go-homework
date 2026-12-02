package services

import (
	"04work/model"
	"04work/utils"

	"gorm.io/gorm"
)

type PostService struct {
	db *gorm.DB
}

func NewPostService(db *gorm.DB) *PostService {
	return &PostService{db: db}
}

func (s *PostService) CreatePost(req *model.CreatePostRequest) (*model.Post, error) {
	// 检查帖子标题是否已存在
	var existingPost model.Post
	if err := s.db.Where("title = ?", req.Title).First(&existingPost).Error; err == nil {
		return nil, utils.NewAppError(409, "Post title already exists")
	}

	// 创建用户
	post := model.Post{
		Title:   req.Title,
		Content: req.Content,
		UserID:  req.UserID,
	}
	if err := s.db.Create(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (s *PostService) UpdatePost(req *model.UpdatePostRequest) (*model.Post, error) {
	// 检查帖子标题是否已存在
	var existingPost model.Post
	if err := s.db.Where("id = ?", req.ID).First(&existingPost).Error; err != nil {
		return nil, utils.NewAppError(409, "PostId no exists")
	}

	// 创建用户
	post := model.Post{
		Title:   req.Title,
		Content: req.Content,
	}
	if err := s.db.Where("id = ?", req.ID).Updates(&post).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (s *PostService) QueryPostsPage(req *model.QueryPageRequest) (*model.PageResult, error) {
	// 检查帖子标题是否已存在
	var postPage []model.Post
	var offset int
	if req.Pages > 0 && req.Size > 0 {
		offset = (req.Pages - 1) * req.Size
	} else {
		offset = 0
		req.Size = 10
	}
	if err := s.db.Offset(offset).Limit(req.Size).Order("created_at desc").Find(&postPage).Error; err != nil {
		return nil, utils.NewAppError(409, "Post no exists")
	}
	var total int64
	s.db.Model(model.Post{}).Count(&total)

	return &model.PageResult{Total: total, Data: postPage}, nil
}

func (s *PostService) QueryPostByPostId(postId int) (*model.Post, error) {
	// 检查帖子标题是否已存在
	var existingPost model.Post
	if err := s.db.Where("id = ?", postId).First(&existingPost).Error; err != nil {
		return nil, utils.NewAppError(409, "Post no exists")
	}

	return &existingPost, nil
}

func (s *PostService) DeleteByPostId(postId int) error {
	s.db.Transaction(func(tx *gorm.DB) error {
		// 检查帖子标题是否已存在
		var existingPost model.Post
		if err := s.db.Model(model.Post{}).Where("id = ?", postId).Delete(&existingPost).Error; err != nil {
			return utils.NewAppError(409, "Postid no exists")
		}
		//删除该文章评论
		s.db.Model(model.Comment{}).Where("id = ?", postId).Delete(&model.Comment{})
		return nil
	})
	return nil

}

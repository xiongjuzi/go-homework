package handlers

import (
	"04work/model"
	"04work/services"
	"04work/utils"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	postService *services.PostService
}

func NewPostHandler(postService *services.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	fmt.Println("userID:", userID)
	var req model.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, parseValidationErrors(err))
		return
	}
	req.UserID = int(userID.(uint)) // Asserting userID to int
	post, err := h.postService.CreatePost(&req)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, model.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		UserId:    post.UserID,
		CreatedAt: post.CreatedAt,
	})
}

func (h *PostHandler) UpdatePost(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	fmt.Println("userID:", userID)
	var req model.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, parseValidationErrors(err))
		return
	}
	req.UserID = int(userID.(uint))
	post, err := h.postService.UpdatePost(&req)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, model.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		UserId:    post.UserID,
		CreatedAt: post.CreatedAt,
	})
}

func (h *PostHandler) QueryById(c *gin.Context) {
	var postID string = c.PostForm("postID")
	n, err := strconv.Atoi(postID)
	post, err := h.postService.QueryPostByPostId(n)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, model.PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		UserId:    post.UserID,
		CreatedAt: post.CreatedAt,
	})
}

func (h *PostHandler) QueryPage(c *gin.Context) {
	var req model.QueryPageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, parseValidationErrors(err))
		return
	}

	pageResult, err := h.postService.QueryPostsPage(&req)
	if err != nil {
		utils.HandleError(c, err)
		return
	}
	pageResultResp := model.PageResult{
		Total: pageResult.Total,
		Page:  req.Pages,
		Size:  req.Size,
	}
	var resp = []model.PostResponse{}
	if pageResult.Data != nil {
		posts, _ := pageResult.Data.([]model.Post)
		for _, post := range posts {
			resp = append(resp, model.PostResponse{
				ID:        post.ID,
				Title:     post.Title,
				Content:   post.Content,
				UserId:    post.UserID,
				CreatedAt: post.CreatedAt,
			})
		}
	}
	pageResultResp.Data = resp
	utils.Success(c, pageResultResp)
}

func (h *PostHandler) DeletePost(c *gin.Context) {
	//postID, _ := c.Get("postID")
	postID := c.PostForm("postID") // Changed from string to int
	n, err := strconv.Atoi(postID)
	err = h.postService.DeleteByPostId(n)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, gin.H{"message": "Post deleted successfully"})
}

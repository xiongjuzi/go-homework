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

type CommentHandler struct {
	commentService *services.CommentService
}

func NewCommentHandler(commentService *services.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
	}
}

func (h *CommentHandler) CreateComment(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		utils.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	fmt.Println("userID:", userID)
	var req model.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, parseValidationErrors(err))
		return
	}
	req.UserID = int(userID.(uint))
	comm, err := h.commentService.CreateComment(&req)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, model.CommentResponse{
		ID:        comm.ID,
		Content:   comm.Content,
		UserId:    comm.UserID,
		CreatedAt: comm.CreatedAt,
	})
}

func (h *CommentHandler) QueryCommentsByPostId(c *gin.Context) {
	// postID, _ := c.from("postId")
	postID := c.PostForm("postID")
	n, err := strconv.Atoi(postID)
	comments, err := h.commentService.QueryCommentsByPostId(n)
	if err != nil {
		utils.HandleError(c, err)
		return
	}

	utils.Success(c, comments)
}

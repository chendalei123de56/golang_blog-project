package handlers

import (
	"net/http"

	"golang_blog-project/database"
	"golang_blog-project/logger"
	"golang_blog-project/models"

	"github.com/gin-gonic/gin"
)

// CreateCommentRequest 创建评论请求
type CreateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1"`
}

// CommentResponse 评论响应
type CommentResponse struct {
	ID        uint   `json:"id"`
	Content   string `json:"content"`
	UserID    uint   `json:"user_id"`
	Username  string `json:"username"`
	PostID    uint   `json:"post_id"`
	CreatedAt string `json:"created_at"`
}

// CreateComment 创建评论（需认证）
func CreateComment(c *gin.Context) {
	postID := c.Param("id")

	// 检查文章是否存在
	var post models.Post
	if err := database.DB.First(&post, postID).Error; err != nil {
		logger.Log.Warnf("文章不存在，无法评论: ID=%s", postID)
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warnf("创建评论请求参数无效: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数无效: " + err.Error()})
		return
	}

	userID := c.GetUint("user_id")

	comment := models.Comment{
		Content: req.Content,
		UserID:  userID,
		PostID:  post.ID,
	}

	if err := database.DB.Create(&comment).Error; err != nil {
		logger.Log.Errorf("创建评论失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建评论失败"})
		return
	}

	// 重新查询以获取关联的 User 信息
	database.DB.Preload("User").First(&comment, comment.ID)

	logger.Log.Infof("评论创建成功: ID=%d, 文章ID=%s, 用户ID=%d", comment.ID, postID, userID)
	c.JSON(http.StatusCreated, gin.H{
		"message": "评论发表成功",
		"comment": toCommentResponse(comment),
	})
}

// GetComments 获取某篇文章的评论列表
func GetComments(c *gin.Context) {
	postID := c.Param("id")

	// 检查文章是否存在
	var post models.Post
	if err := database.DB.First(&post, postID).Error; err != nil {
		logger.Log.Warnf("文章不存在: ID=%s", postID)
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	var comments []models.Comment
	if err := database.DB.Where("post_id = ?", post.ID).Preload("User").Order("created_at asc").Find(&comments).Error; err != nil {
		logger.Log.Errorf("获取评论列表失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取评论列表失败"})
		return
	}

	var commentResponses []CommentResponse
	for _, comment := range comments {
		commentResponses = append(commentResponses, toCommentResponse(comment))
	}

	c.JSON(http.StatusOK, gin.H{"comments": commentResponses})
}

// toCommentResponse 将 Comment 模型转换为响应格式
func toCommentResponse(comment models.Comment) CommentResponse {
	username := ""
	if comment.User.ID != 0 {
		username = comment.User.Username
	}
	return CommentResponse{
		ID:        comment.ID,
		Content:   comment.Content,
		UserID:    comment.UserID,
		Username:  username,
		PostID:    comment.PostID,
		CreatedAt: comment.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

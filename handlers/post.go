package handlers

import (
	"net/http"

	"golang_blog-project/database"
	"golang_blog-project/logger"
	"golang_blog-project/models"

	"github.com/gin-gonic/gin"
)

// CreatePostRequest 创建文章请求
type CreatePostRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=200"`
	Content string `json:"content" binding:"required,min=1"`
}

// UpdatePostRequest 更新文章请求
type UpdatePostRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=200"`
	Content string `json:"content" binding:"required,min=1"`
}

// PostResponse 文章响应
type PostResponse struct {
	ID        uint       `json:"id"`
	Title     string     `json:"title"`
	Content   string     `json:"content"`
	UserID    uint       `json:"user_id"`
	Username  string     `json:"username"`
	CreatedAt string     `json:"created_at"`
	UpdatedAt string     `json:"updated_at"`
}

// PostDetailResponse 文章详情响应（含评论）
type PostDetailResponse struct {
	PostResponse
	Comments []CommentResponse `json:"comments,omitempty"`
}

// CreatePost 创建文章（需认证）
func CreatePost(c *gin.Context) {
	var req CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warnf("创建文章请求参数无效: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数无效: " + err.Error()})
		return
	}

	userID := c.GetUint("user_id")

	post := models.Post{
		Title:   req.Title,
		Content: req.Content,
		UserID:  userID,
	}

	if err := database.DB.Create(&post).Error; err != nil {
		logger.Log.Errorf("创建文章失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建文章失败"})
		return
	}

	logger.Log.Infof("文章创建成功: %s (ID: %d, 作者ID: %d)", post.Title, post.ID, userID)
	c.JSON(http.StatusCreated, gin.H{
		"message": "文章创建成功",
		"post":    toPostResponse(post),
	})
}

// GetPosts 获取文章列表
func GetPosts(c *gin.Context) {
	var posts []models.Post
	if err := database.DB.Preload("User").Order("created_at desc").Find(&posts).Error; err != nil {
		logger.Log.Errorf("获取文章列表失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文章列表失败"})
		return
	}

	var postResponses []PostResponse
	for _, post := range posts {
		postResponses = append(postResponses, toPostResponse(post))
	}

	c.JSON(http.StatusOK, gin.H{"posts": postResponses})
}

// GetPost 获取单篇文章详情
func GetPost(c *gin.Context) {
	id := c.Param("id")

	var post models.Post
	if err := database.DB.Preload("User").First(&post, id).Error; err != nil {
		logger.Log.Warnf("文章不存在: ID=%s", id)
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	// 获取该文章的所有评论
	var comments []models.Comment
	database.DB.Where("post_id = ?", post.ID).Preload("User").Order("created_at asc").Find(&comments)

	var commentResponses []CommentResponse
	for _, comment := range comments {
		commentResponses = append(commentResponses, toCommentResponse(comment))
	}

	c.JSON(http.StatusOK, gin.H{
		"post": PostDetailResponse{
			PostResponse: toPostResponse(post),
			Comments:     commentResponses,
		},
	})
}

// UpdatePost 更新文章（需认证，仅作者可操作）
func UpdatePost(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")

	var post models.Post
	if err := database.DB.First(&post, id).Error; err != nil {
		logger.Log.Warnf("文章不存在: ID=%s", id)
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	// 检查是否作者
	if post.UserID != userID {
		logger.Log.Warnf("无权限更新文章: 用户ID=%d, 文章作者ID=%d", userID, post.UserID)
		c.JSON(http.StatusForbidden, gin.H{"error": "无权更新此文章"})
		return
	}

	var req UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Log.Warnf("更新文章请求参数无效: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数无效: " + err.Error()})
		return
	}

	post.Title = req.Title
	post.Content = req.Content

	if err := database.DB.Save(&post).Error; err != nil {
		logger.Log.Errorf("更新文章失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新文章失败"})
		return
	}

	logger.Log.Infof("文章更新成功: ID=%d", post.ID)
	c.JSON(http.StatusOK, gin.H{
		"message": "文章更新成功",
		"post":    toPostResponse(post),
	})
}

// DeletePost 删除文章（需认证，仅作者可操作）
func DeletePost(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")

	var post models.Post
	if err := database.DB.First(&post, id).Error; err != nil {
		logger.Log.Warnf("文章不存在: ID=%s", id)
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	// 检查是否作者
	if post.UserID != userID {
		logger.Log.Warnf("无权限删除文章: 用户ID=%d, 文章作者ID=%d", userID, post.UserID)
		c.JSON(http.StatusForbidden, gin.H{"error": "无权删除此文章"})
		return
	}

	// 先删除该文章的所有评论
	database.DB.Where("post_id = ?", post.ID).Delete(&models.Comment{})

	// 删除文章
	if err := database.DB.Delete(&post).Error; err != nil {
		logger.Log.Errorf("删除文章失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除文章失败"})
		return
	}

	logger.Log.Infof("文章删除成功: ID=%d", post.ID)
	c.JSON(http.StatusOK, gin.H{"message": "文章删除成功"})
}

// toPostResponse 将 Post 模型转换为响应格式
func toPostResponse(post models.Post) PostResponse {
	username := ""
	if post.User.ID != 0 {
		username = post.User.Username
	}
	return PostResponse{
		ID:        post.ID,
		Title:     post.Title,
		Content:   post.Content,
		UserID:    post.UserID,
		Username:  username,
		CreatedAt: post.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: post.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

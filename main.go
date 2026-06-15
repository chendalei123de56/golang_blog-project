package main

import (
	"golang_blog-project/config"
	"golang_blog-project/database"
	"golang_blog-project/handlers"
	"golang_blog-project/logger"
	"golang_blog-project/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化日志
	logger.Init()
	logger.Log.Info("正在启动博客系统...")

	// 初始化数据库
	database.Init()

	// 创建 Gin 引擎
	r := gin.Default()

	// 根路径健康检查
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "个人博客系统 API",
			"version": "1.0.0",
		})
	})

	// API 路由组
	api := r.Group("/api")
	{
		// 用户认证路由（无需认证）
		auth := api.Group("/")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
		}

		// 文章路由
		posts := api.Group("/posts")
		{
			// 公开接口
			posts.GET("", handlers.GetPosts)          // 获取文章列表
			posts.GET("/:id", handlers.GetPost)       // 获取文章详情

			// 需要认证的接口
			posts.POST("", middleware.AuthMiddleware(), handlers.CreatePost)          // 创建文章
			posts.PUT("/:id", middleware.AuthMiddleware(), handlers.UpdatePost)       // 更新文章
			posts.DELETE("/:id", middleware.AuthMiddleware(), handlers.DeletePost)    // 删除文章

			// 评论路由（嵌套在文章下）
			comments := posts.Group("/:id/comments")
			{
				// 公开接口
				comments.GET("", handlers.GetComments)                        // 获取文章评论列表

				// 需要认证的接口
				comments.POST("", middleware.AuthMiddleware(), handlers.CreateComment) // 发表评论
			}
		}
	}

	// 启动服务
	logger.Log.Infof("服务启动成功，监听端口 %s", config.ServerPort)
	if err := r.Run(config.ServerPort); err != nil {
		logger.Log.Fatalf("服务启动失败: %v", err)
	}
}

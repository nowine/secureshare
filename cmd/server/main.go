package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"secureshare/internal/handlers"
	"secureshare/internal/services"
)

func main() {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)

	// 创建 Gin 引擎
	r := gin.Default()

	// 获取上传路径
	uploadPath := os.Getenv("UPLOAD_PATH")
	if uploadPath == "" {
		uploadPath = "/data/uploads"
	}

	// 初始化服务
	fileService, err := services.NewFileService(uploadPath)
	if err != nil {
		log.Fatalf("Failed to create file service: %v", err)
	}

	// 初始化处理器
	fileHandler := handlers.NewFileHandler(fileService)
	markdownHandler := handlers.NewMarkdownHandler(uploadPath)

	// API 路由组
	api := r.Group("/api")
	{
		// 公开路由
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "pong"})
		})

		// 文件路由
		fileHandler.RegisterRoutes(api)

		// Markdown 渲染路由
		api.GET("/markdown/render", markdownHandler.Render)
	}

	// 健康检查端点 (公开)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "secureshare",
		})
	})

	// 启动服务器
	port := ":8080"
	log.Printf("Starting server on %s", port)
	log.Printf("Upload path: %s", uploadPath)
	if err := r.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

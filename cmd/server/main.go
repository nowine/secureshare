package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"secureshare/internal/database"
	"secureshare/internal/handlers"
	"secureshare/internal/middleware"
	"secureshare/internal/services"
	"secureshare/pkg/jwt"

	"gorm.io/gorm"
)

func main() {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)

	// 创建 Gin 引擎
	r := gin.Default()

	// 获取配置
	uploadPath := os.Getenv("UPLOAD_PATH")
	if uploadPath == "" {
		uploadPath = "/data/files"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "/data/db/secureshare.db"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	jwtDuration := 7 // 默认 7 天

	// 连接数据库
	var db *gorm.DB
	var err error
	
	db, err = database.Connect(dbPath)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// 自动迁移
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 初始化服务
	fileService, err := services.NewFileService(uploadPath)
	if err != nil {
		log.Fatalf("Failed to create file service: %v", err)
	}

	jwtManager := jwt.NewManager(jwtSecret, jwtDuration)
	authService := services.NewAuthService(db, jwtManager, jwtDuration)

	// 初始化处理器
	fileHandler := handlers.NewFileHandler(fileService)
	authHandler := handlers.NewAuthHandler(authService)
	markdownHandler := handlers.NewMarkdownHandler(uploadPath)

	// 白名单路径
	whitelist := []string{
		"/health",
		"/api/ping",
		"/api/auth/login",
		"/api/auth/register",
	}

	// 使用中间件
	r.Use(func(c *gin.Context) {
		// 白名单直接放行
		path := c.Request.URL.Path
		for _, w := range whitelist {
			if path == w {
				c.Next()
				return
			}
		}

		// 其他路径需要认证
		middleware.Auth(authService)(c)
	})

	// API 路由
	api := r.Group("/api")
	{
		// 公开路由
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "pong"})
		})

		// 认证路由（需要在全局中间件之后，但不需要额外认证）
		authHandler.RegisterRoutes(api)

		// 需要认证的路由
		fileHandler.RegisterRoutes(api)
		api.GET("/markdown/render", markdownHandler.Render)
	}

	// 健康检查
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
	log.Printf("Database: %s", dbPath)
	if err := r.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

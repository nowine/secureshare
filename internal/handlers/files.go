package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"secureshare/internal/services"
)

// FileHandler 文件处理器
type FileHandler struct {
	fileService *services.FileService
}

// ListResponse 列表响应
type ListResponse struct {
	Success bool                `json:"success"`
	Path    string              `json:"path"`
	Items   []services.FileInfo `json:"items"`
	Total   int                 `json:"total"`
}

// NewFileHandler 创建文件处理器
func NewFileHandler(fileService *services.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
	}
}

// RegisterRoutes 注册路由
func (h *FileHandler) RegisterRoutes(r *gin.RouterGroup) {
	files := r.Group("/files")
	{
		files.GET("/list", h.List)
		files.GET("/download/*path", h.Download)
		files.HEAD("/download/*path", h.Download) // HEAD 请求支持
		files.GET("/markdown/*path", h.Markdown)
		files.POST("/upload", h.Upload)
		files.DELETE("/delete/*path", h.DeleteFile)
	}
}

// List 文件列表处理
// GET /api/files/list?path=/
func (h *FileHandler) List(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		path = "/"
	}

	// 规范化路径
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) {
		path = "/" + path
	}

	files, err := h.fileService.ListFiles(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: fmt.Sprintf("读取目录失败: %v", err),
		})
		return
	}

	// 按目录/文件分类，名称排序
	// 目录在前，文件在后
	sortFiles(files)

	c.JSON(http.StatusOK, ListResponse{
		Success: true,
		Path:    path,
		Items:   files,
		Total:   len(files),
	})
}

// Download 文件下载处理
// GET /api/files/download/*
func (h *FileHandler) Download(c *gin.Context) {
	path := c.Param("path")
	if path == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "文件路径不能为空"})
		return
	}

	// 规范化路径
	cleanPath := filepath.Clean(path)
	if !filepath.IsAbs(cleanPath) {
		cleanPath = "/" + cleanPath
	}
	path = cleanPath

	// 获取文件完整路径
	filePath, err := h.fileService.GetFilePath(path)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "无效的路径"})
		return
	}

	// 检查文件是否存在
	if !h.fileService.FileExists(path) {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "文件不存在"})
		return
	}

	// 获取文件名
	filename := filepath.Base(path)
	
	// 设置响应头
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", "application/octet-stream")

	// 发送文件
	c.File(filePath)
}

// Upload 文件上传处理
// POST /api/files/upload
// FormData: file (文件), path (可选，默认 /)
func (h *FileHandler) Upload(c *gin.Context) {
	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "请选择要上传的文件"})
		return
	}

	// 获取子目录参数 (可选)
	subPath := c.PostForm("path")
	if subPath == "" {
		subPath = "/"
	}
	subPath = "/" + filepath.Clean(subPath)

	// 创建目标路径
	dstPath := filepath.Join(h.fileService.GetUploadPath(), subPath)
	if err := os.MkdirAll(dstPath, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "创建目录失败"})
		return
	}

	// 目标文件
	dstFile := filepath.Join(dstPath, file.Filename)

	// 保存文件
	if err := c.SaveUploadedFile(file, dstFile); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "保存文件失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"path":    filepath.Join(subPath, file.Filename),
		"size":    file.Size,
	})
}

// DeleteFile 删除文件
// DELETE /api/files/delete/*
func (h *FileHandler) DeleteFile(c *gin.Context) {
	path := c.Param("path")
	if path == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "文件路径不能为空"})
		return
	}

	// 规范化路径
	cleanPath := filepath.Clean(path)
	if !filepath.IsAbs(cleanPath) {
		cleanPath = "/" + cleanPath
	}
	path = cleanPath

	// 获取文件完整路径
	filePath, err := h.fileService.GetFilePath(path)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "无效的路径"})
		return
	}

	// 检查文件是否存在
	if !h.fileService.FileExists(path) {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "文件不存在"})
		return
	}

	// 删除文件
	if err := os.Remove(filePath); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "删除文件失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "文件删除成功",
	})
}

// Markdown 获取 Markdown 文件内容
// GET /api/files/markdown/*
func (h *FileHandler) Markdown(c *gin.Context) {
	path := c.Param("path")
	if path == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "文件路径不能为空"})
		return
	}

	// 规范化路径
	cleanPath := filepath.Clean(path)
	if !filepath.IsAbs(cleanPath) {
		cleanPath = "/" + cleanPath
	}
	path = cleanPath

	// 获取文件完整路径
	filePath, err := h.fileService.GetFilePath(path)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "无效的路径"})
		return
	}

	// 检查文件是否存在
	if !h.fileService.FileExists(path) {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "文件不存在"})
		return
	}

	// 读取文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "读取文件失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"content": string(content),
		"path":    path,
	})
}

// sortFiles 按目录/文件分类排序
func sortFiles(files []services.FileInfo) {
	// 使用冒泡排序
	n := len(files)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			// 如果 j 是文件而 j+1 是目录，交换
			if !files[j].IsDir && files[j+1].IsDir {
				files[j], files[j+1] = files[j+1], files[j]
				continue
			}
			// 同类型按名称排序
			if files[j].IsDir == files[j+1].IsDir && files[j].Name > files[j+1].Name {
				files[j], files[j+1] = files[j+1], files[j]
			}
		}
	}
}

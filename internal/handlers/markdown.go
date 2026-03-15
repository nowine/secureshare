package handlers

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

// MarkdownHandler Markdown 处理器
type MarkdownHandler struct {
	uploadPath string
	markdown   goldmark.Markdown
}

// NewMarkdownHandler 创建 Markdown 处理器
func NewMarkdownHandler(uploadPath string) *MarkdownHandler {
	// 配置 Goldmark，启用常用扩展
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.Linkify,
			extension.TaskList,
			extension.Table,
			extension.Strikethrough,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			html.WithXHTML(),
		),
	)

	return &MarkdownHandler{
		uploadPath: uploadPath,
		markdown:   md,
	}
}

// Render 渲染 Markdown 文件为 HTML
// GET /api/markdown/render?path=/xxx/xxx.md
func (h *MarkdownHandler) Render(c *gin.Context) {
	relPath := c.Query("path")
	if relPath == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "请提供文件路径"})
		return
	}

	// 安全检查：防止路径遍历攻击
	relPath = sanitizePath(relPath)

	// 如果路径为空或者变成根目录，拒绝访问
	if relPath == "" || relPath == "." {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "无效的文件路径"})
		return
	}

	// 构建完整文件路径
	fullPath := filepath.Join(h.uploadPath, relPath)

	// 检查文件是否存在
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "文件不存在"})
		return
	}

	// 读取 Markdown 文件内容
	content, err := os.ReadFile(fullPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "读取文件失败"})
		return
	}

	// 渲染 Markdown 为 HTML
	var buf bytes.Buffer
	if err := h.markdown.Convert(content, &buf); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "渲染 Markdown 失败"})
		return
	}

	// 返回 HTML 内容
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, buf.String())
}

// sanitizePath 清理路径，防止路径遍历攻击
func sanitizePath(relPath string) string {
	// 移除开头的 /
	if len(relPath) > 0 && relPath[0] == '/' {
		relPath = relPath[1:]
	}

	// 空路径直接返回
	if relPath == "" {
		return ""
	}

	// 移除 .. 和危险的路径遍历
	relPath = filepath.Clean(relPath)

	// 重新添加 /
	if len(relPath) > 0 && relPath[0] != '/' {
		relPath = "/" + relPath
	}

	return relPath
}

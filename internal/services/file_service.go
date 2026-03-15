package services

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// FileInfo 文件信息
type FileInfo struct {
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	Size      int64     `json:"size"`
	IsDir     bool      `json:"is_dir"`
	Modified  time.Time `json:"modified"`
	Extension string    `json:"extension,omitempty"`
}

// FileService 文件服务 (简化版，无数据库)
type FileService struct {
	uploadPath string
}

// NewFileService 创建文件服务
func NewFileService(uploadPath string) (*FileService, error) {
	// 确保上传目录存在
	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	return &FileService{
		uploadPath: uploadPath,
	}, nil
}

// GetUploadPath 获取上传路径
func (s *FileService) GetUploadPath() string {
	return s.uploadPath
}

// ListFiles 列出目录下的文件
func (s *FileService) ListFiles(path string) ([]FileInfo, error) {
	fullPath := filepath.Join(s.uploadPath, path)
	
	// 安全检查：防止路径遍历
	absUpload, err := filepath.Abs(s.uploadPath)
	if err != nil {
		return nil, err
	}
	absPath, err := filepath.Abs(fullPath)
	if err != nil {
		return nil, err
	}
	if !isSubPath(absUpload, absPath) {
		return nil, fmt.Errorf("invalid path")
	}

	// 如果目录不存在，创建它
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		if err := os.MkdirAll(fullPath, 0755); err != nil {
			return nil, err
		}
	}

	entries, err := os.ReadDir(fullPath)
	if err != nil {
		return nil, err
	}

	var files []FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		
		filePath := filepath.Join(path, entry.Name())
		ext := ""
		if !entry.IsDir() {
			ext = filepath.Ext(entry.Name())
		}
		
		files = append(files, FileInfo{
			Name:      entry.Name(),
			Path:      filePath,
			Size:      info.Size(),
			IsDir:     entry.IsDir(),
			Modified:  info.ModTime(),
			Extension: ext,
		})
	}

	return files, nil
}

// GetFilePath 获取文件的完整路径
func (s *FileService) GetFilePath(relativePath string) (string, error) {
	fullPath := filepath.Join(s.uploadPath, relativePath)
	
	// 安全检查：防止路径遍历
	absUpload, err := filepath.Abs(s.uploadPath)
	if err != nil {
		return "", err
	}
	absPath, err := filepath.Abs(fullPath)
	if err != nil {
		return "", err
	}
	if !isSubPath(absUpload, absPath) {
		return "", fmt.Errorf("invalid path")
	}

	return fullPath, nil
}

// FileExists 检查文件是否存在
func (s *FileService) FileExists(path string) bool {
	fullPath := filepath.Join(s.uploadPath, path)
	_, err := os.Stat(fullPath)
	return err == nil
}

// isSubPath 检查 path 是否是 base 的子目录
func isSubPath(base, path string) bool {
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return false
	}
	// 检查是否包含上级目录
	return !containsParentDir(rel)
}

// containsParentDir 检查路径是否包含上级目录引用
func containsParentDir(path string) bool {
	if path == ".." {
		return true
	}
	sep := string(filepath.Separator)
	if path == ".."+sep || path == ".."+sep+".." {
		return true
	}
	return false
}

// WalkDir 遍历目录
func (s *FileService) WalkDir(path string, fn func(path string, info fs.DirEntry) error) error {
	fullPath := filepath.Join(s.uploadPath, path)
	return filepath.WalkDir(fullPath, func(path string, info fs.DirEntry, err error) error {
		return fn(path, info)
	})
}

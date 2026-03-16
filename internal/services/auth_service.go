package services

import (
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"secureshare/internal/database"
	"secureshare/pkg/jwt"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound     = errors.New("用户不存在")
	ErrInvalidPassword = errors.New("密码错误")
	ErrUserExists      = errors.New("用户已存在")
)

type AuthService struct {
	db            *gorm.DB
	jwtManager    *jwt.Manager
	tokenDuration int
}

func NewAuthService(db *gorm.DB, jwtManager *jwt.Manager, tokenDuration int) *AuthService {
	return &AuthService{
		db:            db,
		jwtManager:    jwtManager,
		tokenDuration: tokenDuration,
	}
}

type LoginResult struct {
	Token string       `json:"token"`
	User  database.User `json:"user"`
}

// CreateUser 创建用户
func (s *AuthService) CreateUser(username, password string) error {
	// 检查用户是否已存在
	var count int64
	s.db.Model(&database.User{}).Where("username = ?", username).Count(&count)
	if count > 0 {
		return ErrUserExists
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 创建用户
	user := database.User{
		Username:  username,
		Password:  string(hashedPassword),
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}

	return s.db.Create(&user).Error
}

// Login 用户登录
func (s *AuthService) Login(username, password string) (*LoginResult, error) {
	var user database.User
	err := s.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, ErrInvalidPassword
	}

	// 生成 Token
	token, err := s.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token: token,
		User:  user,
	}, nil
}

// ValidateToken 验证 Token
func (s *AuthService) ValidateToken(tokenString string) (*jwt.Claims, error) {
	return s.jwtManager.ValidateToken(tokenString)
}

// GetUserByID 根据 ID 获取用户
func (s *AuthService) GetUserByID(userID uint) (*database.User, error) {
	var user database.User
	err := s.db.First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

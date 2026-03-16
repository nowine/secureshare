package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 用户模型
type User struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Username  string `gorm:"uniqueIndex;not null" json:"username"`
	Password  string `gorm:"not null" json:"-"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

// Connect 连接数据库
func Connect(dbPath string) (*gorm.DB, error) {
	// 确保目录存在
	// dir := filepath.Dir(dbPath)
	// if err := os.MkdirAll(dir, 0755); err != nil {
	// 	return nil, err
	// }

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}

	log.Printf("数据库连接成功: %s", dbPath)
	return db, nil
}

// AutoMigrate 自动迁移
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{})
}

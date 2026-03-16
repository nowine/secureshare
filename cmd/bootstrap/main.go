package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Username  string `gorm:"uniqueIndex;not null"`
	Password  string `gorm:"not null"`
	CreatedAt int64
	UpdatedAt int64
}

func (User) TableName() string {
	return "users"
}

func main() {
	dbPath := flag.String("db", "/data/files/secureshare.db", "数据库路径")
	flag.Parse()

	fmt.Println("========================================")
	fmt.Println("   SecureShare 管理员初始化工具")
	fmt.Println("========================================")
	fmt.Println()

	// 交互式输入用户名
	username := prompt("请输入管理员用户名: ")
	if username == "" {
		log.Fatal("错误：用户名不能为空")
	}

	// 密码输入（不显示明文）
	password := promptPassword("请输入管理员密码（至少 6 位）: ")
	if len(password) < 6 {
		log.Fatal("错误：密码长度至少 6 个字符")
	}

	// 确认密码
	passwordConfirm := promptPassword("请再次输入密码确认: ")
	if password != passwordConfirm {
		log.Fatal("错误：两次输入的密码不一致")
	}

	fmt.Println()
	fmt.Println("正在创建管理员账户...")

	// 连接数据库
	db, err := gorm.Open(sqlite.Open(*dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// 自动迁移
	if err := db.AutoMigrate(&User{}); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 检查用户是否已存在
	var count int64
	db.Model(&User{}).Where("username = ?", username).Count(&count)
	if count > 0 {
		log.Fatalf("错误：用户 '%s' 已存在", username)
	}

	// 密码哈希（使用与登录相同的 bcrypt 方法）
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("密码加密失败: %v", err)
	}

	// 创建用户
	now := time.Now().Unix()
	user := User{
		Username:  username,
		Password:  string(hashedPassword),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := db.Create(&user).Error; err != nil {
		log.Fatalf("创建用户失败: %v", err)
	}

	fmt.Println()
	fmt.Println("========================================")
	fmt.Printf("✓ 管理员 '%s' 创建成功！\n", username)
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("请使用以下凭据登录:")
	fmt.Printf("  用户名: %s\n", username)
	fmt.Println("  密码: ********")
	fmt.Println()
}

func prompt(msg string) string {
	fmt.Print(msg)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}

func promptPassword(msg string) string {
	fmt.Print(msg)
	password, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		log.Fatalf("读取密码失败: %v", err)
	}
	return string(password)
}

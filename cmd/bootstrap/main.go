package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"syscall"
	"time"

	"golang.org/x/term"
)

type Config struct {
	APIURL       string
	BootstrapToken string
}

func main() {
	config := parseFlags()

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

	// 调用 API 创建用户
	err := createUser(config, username, password)
	if err != nil {
		log.Fatalf("创建失败: %v", err)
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
	fmt.Println("提示: 首次登录后建议立即修改密码")
}

func parseFlags() *Config {
	apiURL := flag.String("api", "http://localhost:8080", "API 服务器地址")
	token := flag.String("token", os.Getenv("BOOTSTRAP_TOKEN"), "Bootstrap Token")
	flag.Parse()

	return &Config{
		APIURL:        *apiURL,
		BootstrapToken: *token,
	}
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

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	Success  bool   `json:"success"`
	Username string `json:"username,omitempty"`
	Error    string `json:"error,omitempty"`
}

func createUser(config *Config, username, password string) error {
	url := fmt.Sprintf("%s/api/auth/register", config.APIURL)

	reqBody := RegisterRequest{
		Username: username,
		Password: password,
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if config.BootstrapToken != "" {
		req.Header.Set("X-Bootstrap-Token", config.BootstrapToken)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	var result RegisterResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if !result.Success {
		if result.Error != "" {
			return fmt.Errorf(result.Error)
		}
		return fmt.Errorf("创建失败，服务器返回错误")
	}

	return nil
}

package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

// loadEnv đọc file .env và nạp các biến vào môi trường (chỉ nếu chưa được đặt từ trước)
func loadEnv(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return // File .env không tồn tại, bỏ qua
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			// Không ghi đè nếu biến đã được đặt sẵn từ hệ thống
			if os.Getenv(key) == "" {
				os.Setenv(key, value)
			}
		}
	}
}

// getEnv đọc biến môi trường, trả về fallback nếu không tìm thấy
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func ConnectDatabase() {
	// Nạp biến từ file .env (nếu có)
	loadEnv(".env")

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&tls=skip-verify",
		getEnv("DB_USER", ""),
		getEnv("DB_PASSWORD", ""),
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "3306"),
		getEnv("DB_NAME", "defaultdb"),
	)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Không thể kết nối tới MySQL Database: ", err)
	}

	DB = database
	log.Println("Chúc mừng! Kết nối MySQL Database thành công!")
}

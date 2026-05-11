package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config — структура, в которой хранятся все настройки
type Config struct {
	Port      string
	DBDSN     string
	JWTSecret string
	PGPSecret string
	SMTPHost  string
	SMTPPort  string
	SMTPUser  string
	SMTPPass  string
}

// LoadConfig читает файл .env и заполняет структуру Config
func LoadConfig() *Config {
	// Загружаем файл .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Предупреждение: .env файл не найден, используются системные переменные")
	}

	return &Config{
		Port:      getEnv("PORT", "8080"),
		DBDSN:     getEnv("DB_DSN", ""),
		JWTSecret: getEnv("JWT_SECRET", "default_secret"),
		PGPSecret: getEnv("PGP_SECRET", "default_pgp"),
		SMTPHost:  getEnv("SMTP_HOST", ""),
		SMTPPort:  getEnv("SMTP_PORT", "587"),
		SMTPUser:  getEnv("SMTP_USER", ""),
		SMTPPass:  getEnv("SMTP_PASS", ""),
	}
}

// Вспомогательная функция, чтобы вернуть дефолтное значение, если переменная не задана
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

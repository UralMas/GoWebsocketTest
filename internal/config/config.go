package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config структура конфигурации приложения
type Config struct {
	DBUser     string
	DBPassword string
	DBHost     string
	DBPort     string
	DBName     string
	WSPort     string
}

// LoadConfig загружает конфигурацию из .env файла
func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println("Предупреждение: файл .env не найден, используются переменные окружения")
	}

	config := &Config{
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBName:     getEnv("DB_NAME", "chat_db"),
		WSPort:     getEnv("WS_PORT", "8080"),
	}

	return config, nil
}

// getEnv вспомогательная функция для получения переменных окружения с значением по умолчанию
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

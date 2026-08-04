package database

import (
	"database/sql"
	"fmt"
	"log"

	"chat-app/internal/config"

	_ "github.com/go-sql-driver/mysql"
)

// DBMessage структура сообщения из БД
type DBMessage struct {
	ID      int    `json:"id"`
	UserID  int    `json:"user_id"`
	Message string `json:"message"`
}

var db *sql.DB

// Connect подключается к MySQL
func Connect(cfg *config.Config) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("ошибка подключения к БД: %v", err)
	}

	err = db.Ping()
	if err != nil {
		return fmt.Errorf("ошибка проверки подключения к БД: %v", err)
	}

	log.Println("Успешное подключение к MySQL")
	return nil
}

// Close закрывает соединение с БД
func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

// GetDB возвращает экземпляр БД
func GetDB() *sql.DB {
	return db
}

// CreateTable создает таблицу messages
func CreateTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS messages (
		id INT AUTO_INCREMENT PRIMARY KEY,
		user_id INT NOT NULL,
		message TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`

	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("ошибка создания таблицы: %v", err)
	}

	log.Println("Таблица messages успешно создана или уже существует")
	return nil
}

// GetMessageHistory получает историю сообщений по user_id
func GetMessageHistory(userID int) ([]DBMessage, error) {
	query := "SELECT id, user_id, message FROM messages WHERE user_id = ? ORDER BY id ASC"
	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения истории: %v", err)
	}
	defer rows.Close()

	var messages []DBMessage
	for rows.Next() {
		var msg DBMessage
		err := rows.Scan(&msg.ID, &msg.UserID, &msg.Message)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования строки: %v", err)
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

// SaveMessage сохраняет сообщение в БД
func SaveMessage(userID int, message string) error {
	query := "INSERT INTO messages (user_id, message) VALUES (?, ?)"
	_, err := db.Exec(query, userID, message)
	if err != nil {
		return fmt.Errorf("ошибка сохранения сообщения: %v", err)
	}
	return nil
}

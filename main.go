package main

import (
	"log"
	"net/http"
	"strconv"

	"chat-app/internal/config"
	"chat-app/internal/database"
	"chat-app/internal/websocket"

	gorillaWS "github.com/gorilla/websocket"
)

var hub *websocket.Hub

func main() {
	// Загружаем конфигурацию
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	// Подключаемся к БД
	err = database.Connect(cfg)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	defer database.Close()

	// Создаем таблицу
	err = database.CreateTable()
	if err != nil {
		log.Fatalf("Ошибка создания таблицы: %v", err)
	}

	// Создаем и запускаем хаб
	hub = websocket.NewHub()
	go hub.Run()

	// Настраиваем маршруты
	http.HandleFunc("/ws", handleWebSocket)
	http.HandleFunc("/", serveStatic)

	// Запускаем сервер
	port := cfg.WSPort
	log.Printf("Сервер запущен на порту %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// handleWebSocket обрабатывает WebSocket подключения
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Получаем user_id из URL
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		http.Error(w, "user_id обязателен", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "неверный user_id", http.StatusBadRequest)
		return
	}

	// Настройка WebSocket
	upgrader := gorillaWS.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Ошибка upgrade WebSocket: %v", err)
		return
	}

	// Создаем клиента
	client := websocket.NewClient(hub, conn, userID)

	// Регистрируем клиента в хабе
	hub.Register <- client

	// Отправляем историю сообщений
	go client.SendHistory()

	// Запускаем горутины для чтения и записи
	go client.WritePump()
	go client.ReadPump()
}

// serveStatic обслуживает статические файлы
func serveStatic(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/index.html")
}

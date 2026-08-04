package websocket

import (
	"encoding/json"
	"log"

	"chat-app/internal/database"

	"github.com/gorilla/websocket"
)

// Client представляет подключенного клиента WebSocket
type Client struct {
	Hub    *Hub
	Conn   *websocket.Conn
	UserID int
	Send   chan []byte
}

// Message структура сообщения WebSocket
type Message struct {
	UserID  int    `json:"user_id"`
	Content string `json:"content"`
	Type    string `json:"type"`
}

// NewClient создает нового клиента
func NewClient(hub *Hub, conn *websocket.Conn, userID int) *Client {
	return &Client{
		Hub:    hub,
		Conn:   conn,
		UserID: userID,
		Send:   make(chan []byte, 256),
	}
}

// ReadPump читает сообщения от клиента
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			log.Printf("Ошибка чтения сообщения от user_id %d: %v", c.UserID, err)
			break
		}

		var msg Message
		err = json.Unmarshal(message, &msg)
		if err != nil {
			log.Printf("Ошибка парсинга сообщения от user_id %d: %v", c.UserID, err)
			continue
		}

		// Сохраняем сообщение в БД
		err = database.SaveMessage(c.UserID, msg.Content)
		if err != nil {
			log.Printf("Ошибка сохранения сообщения от user_id %d: %v", c.UserID, err)
			continue
		}

		// Подготавливаем сообщение для рассылки
		response := map[string]interface{}{
			"type":    "new_message",
			"user_id": c.UserID,
			"content": msg.Content,
		}

		data, err := json.Marshal(response)
		if err != nil {
			log.Printf("Ошибка маршалинга ответа: %v", err)
			continue
		}

		// Отправляем сообщение всем клиентам
		c.Hub.Broadcast <- data
	}
}

// WritePump отправляет сообщения клиенту
func (c *Client) WritePump() {
	defer func() {
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			err := c.Conn.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				log.Printf("Ошибка записи сообщения user_id %d: %v", c.UserID, err)
				return
			}
		}
	}
}

// SendHistory отправляет историю сообщений клиенту
func (c *Client) SendHistory() {
	history, err := database.GetMessageHistory(c.UserID)
	if err != nil {
		log.Printf("Ошибка получения истории для user_id %d: %v", c.UserID, err)
		return
	}

	response := map[string]interface{}{
		"type":    "history",
		"history": history,
	}

	data, err := json.Marshal(response)
	if err != nil {
		log.Printf("Ошибка маршалинга истории: %v", err)
		return
	}

	c.Send <- data
}

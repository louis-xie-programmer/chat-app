package backend

// WebSocketConnWrapper 把具体 websocket.Conn 放在这个文件里，便于 hub.go 引用
import (
	"github.com/gorilla/websocket"
	"net/http"
	"time"
	"log"
)

// wrapper type so hub.go can reference pointer type without importing gorilla there
type WebSocketConnWrapper = websocket.Conn

// upgrader exported here
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// reader loop: read JSON messages from client, save to DB and broadcast
func handleWSConnection(conn *websocket.Conn, hub *Hub, name string, initialRoom string) {
	client := &Client{
		Conn:     conn,
		SendChan: make(chan Message, 32),
		Name:     name,
		Room:     initialRoom,
	}

	hub.register <- client

	// writer
	go func() {
		defer func() {
			_ = conn.Close()
		}()
		for msg := range client.SendChan {
			if err := conn.WriteJSON(msg); err != nil {
				return
			}
		}
	}()

	// reader
	defer func() {
		hub.unregister <- client
		_ = conn.Close()
	}()

	conn.SetReadLimit(5120 * 1024) // allow images (base64) bigger maybe, tune as needed
	for {
		var incoming struct {
			Username  string `json:"username"`
			Room      string `json:"room"`
			Type      string `json:"type"`
			Content   string `json:"content"`
			Timestamp string `json:"timestamp"`
		}
		if err := conn.ReadJSON(&incoming); err != nil {
			// client disconnected
			return
		}

		// update client name/room if provided
		if incoming.Username != "" {
			client.Name = incoming.Username
		}
		if incoming.Room != "" {
			client.Room = incoming.Room
		}

		// parse timestamp
		t := time.Now()
		if incoming.Timestamp != "" {
			if parsed, err := time.Parse(time.RFC3339Nano, incoming.Timestamp); err == nil {
				t = parsed
			}
		}
		msg := Message{
			Username:  incoming.Username,
			Room:      incoming.Room,
			Type:      incoming.Type,
			Content:   incoming.Content,
			Timestamp: t,
		}

		// persist
		if _, err := SaveMessage(msg); err != nil {
			log.Println("SaveMessage err:", err)
		}
		// broadcast
		hub.broadcast <- msg
	}
}
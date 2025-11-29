package backend

import (
	"context"
	"log"
	"net/http"
	"time"
)

// ChatService 绑定到 Wails 前端
type ChatService struct {
	hub *Hub
}

func NewChatService(hub *Hub) *ChatService {
	return &ChatService{hub: hub}
}

// StartWebSocketServer 启动 ws 服务（在后台 goroutine）
func (s *ChatService) StartWebSocketServer() string {
	go func() {
		http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
			// params: ?name=...&room=...
			name := r.URL.Query().Get("name")
			room := r.URL.Query().Get("room")
			if room == "" {
				room = "general"
			}
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				log.Println("ws upgrade:", err)
				return
			}
			handleWSConnection(conn, s.hub, name, room)
		})
		log.Println("Starting WebSocket server on :8081")
		if err := http.ListenAndServe(":8081", nil); err != nil {
			log.Println("ws server err:", err)
		}
	}()
	return "ok"
}

// GetMessages 返回房间历史消息（limit 最多条数）
func (s *ChatService) GetMessages(ctx context.Context, room string, limit int) ([]Message, error) {
	if limit <= 0 {
		limit = 500
	}
	msgs, err := GetMessagesByRoom(room, limit)
	return msgs, err
}

func (s *ChatService) GetRooms(ctx context.Context) ([]string, error) {
	return GetAllRooms()
}

func (s *ChatService) CreateRoom(ctx context.Context, name string) (string, error) {
	if name == "" {
		return "invalid", nil
	}
	if err := CreateRoom(name); err != nil {
		return "error", err
	}
	return "ok", nil
}

func (s *ChatService) GetOnlineUsers(ctx context.Context, room string) ([]string, error) {
	users := s.hub.GetOnlineUsers(room)
	return users, nil
}

func (s *ChatService) RecallMessage(ctx context.Context, id int) (string, error) {
	if err := DeleteMessageByID(id); err != nil {
		return "error", err
	}
	// broadcast a recall event (we'll send a message with type="recall" and content=id)
	s.hub.broadcast <- Message{
		Username:  "system",
		Room:      "", // broadcast to all rooms? better broadcast to all clients and they filter
		Type:      "recall",
		Content:   "", // we will make clients request deletion by id via separate event if needed
		Timestamp: Now(),
	}
	return "ok", nil
}

// helper
func Now() (t time.Time) {
	return time.Now()
}

package backend

import "time"

// Message 存储消息
type Message struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Room      string    `json:"room"`
	Type      string    `json:"type"`    // "text" | "emoji" | "image"
	Content   string    `json:"content"` // 文本或 base64 image data or image path
	Timestamp time.Time `json:"timestamp"`
}

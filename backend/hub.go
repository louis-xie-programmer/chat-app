package backend

import (
	"sync"
)

type Client struct {
	Conn     *WebSocketConnWrapper // wrapper around gorilla websocket.Conn to avoid import in this file
	SendChan chan Message
	Name     string
	Room     string
}

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	mu         sync.Mutex
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan Message),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = true
			h.mu.Unlock()
		case c := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.SendChan)
			}
			h.mu.Unlock()
		case msg := <-h.broadcast:
			h.mu.Lock()
			for c := range h.clients {
				if c.Room == msg.Room {
					// non-blocking send
					select {
					case c.SendChan <- msg:
					default:
					}
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) GetOnlineUsers(room string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	set := map[string]bool{}
	for c := range h.clients {
		if c.Room == room && c.Name != "" {
			set[c.Name] = true
		}
	}
	var users []string
	for u := range set {
		users = append(users, u)
	}
	return users
}

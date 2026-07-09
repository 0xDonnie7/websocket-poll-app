package server

import (
	"github.com/0xdonnie/poll-app/internal/message"
	"github.com/gorilla/websocket"
)

// manages all connected clients, broadcasts results
type Hub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan message.Message
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan message.Message),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case conn := <-h.register:
			h.clients[conn] = true

		case conn := <-h.unregister:
			if _, ok := h.clients[conn]; ok {
				delete(h.clients, conn)
				conn.Close()
			}

		case message := <-h.broadcast:
			for conn := range h.clients {
				if err := conn.WriteJSON(message); err != nil {
					conn.Close()
					delete(h.clients, conn)
				}
			}

		}
	}
}

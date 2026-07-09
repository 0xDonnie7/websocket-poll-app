package server

import (
	"log"
	"net/http"

	"github.com/0xdonnie/poll-app/internal/message"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func ServeWS(hub *Hub, poll *Poll, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil) //convert http connection to websocket connection
	if err != nil {
		http.Error(w, "failed to upgrade connection", http.StatusInternalServerError)
		return
	}

	hub.register <- conn

	go handleClient(hub, poll, conn)
}

func handleClient(hub *Hub, poll *Poll, conn *websocket.Conn) {
	defer func() {
		hub.unregister <- conn
	}()

	for {
		var vote message.Message
		if err := conn.ReadJSON(&vote); err != nil {
			log.Println("error reading json:", err)
			return
		}

		if ok := poll.AddVote(vote.Option); !ok {
			continue
		}

		hub.broadcast <- message.Message{
			Type:    "result",
			Tallies: poll.Snapshot(),
		}

	}
}

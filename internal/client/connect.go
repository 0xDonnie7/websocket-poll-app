package client

import (
	"log"

	"github.com/0xdonnie/poll-app/internal/message"
	"github.com/gorilla/websocket"
)

//websocket.Dial(), connection setup

func Connect(url string) *websocket.Conn {
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatal("dial error:", err)
	}
	return conn
}

func ListenForResult(conn *websocket.Conn) {
	for {
		var msg message.Message
		if err := conn.ReadJSON(&msg); err != nil {
			log.Println("error reading json:", err)
			return
		}

		if msg.Type == "result" {
			printResults(msg.Tallies)
		}
	}
}

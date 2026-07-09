package main

import (
	"log"
	"net/http"

	"github.com/0xdonnie/poll-app/internal/server"
)

// starts the HTTP server, registers /ws

func main() {
	hub := server.NewHub()
	go hub.Run()

	poll := server.NewPoll([]string{"Go", "Java", "Typescript", "Python"})

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		server.ServeWS(hub, poll, w, r)
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}

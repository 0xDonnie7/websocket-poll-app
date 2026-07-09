package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/0xdonnie/poll-app/internal/client"
	"github.com/0xdonnie/poll-app/internal/message"
)

// CLI entrypoint - dials server, reads terminal input
func main() {
	conn := client.Connect("ws://localhost:8080/ws")
	defer conn.Close()

	go client.ListenForResult(conn)

	fmt.Println("Connected. Type an option to vote (Go, Java, Typescript, Python) or 'quit' to exit.")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "quit" {
			break
		}

		if input == "" {
			continue
		}

		vote := message.Message{
			Type:   "vote",
			Option: input,
		}

		if err := conn.WriteJSON(vote); err != nil {
			fmt.Println("failed to send vote:", err)
			break
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("error reading input:", err)
	}
}

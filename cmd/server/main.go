package main

import (
	"encoding/json"
	"log"
	"net"

	"github.com/ratanraj/foochat"
)

func handleConnection(conn net.Conn, server *foochat.Server) {
	var msg foochat.Message
	defer conn.Close()

	if err := json.NewDecoder(conn).Decode(&msg); err != nil {
		log.Printf("failed to read message: %v", err)
		return
	}

	encoder := json.NewEncoder(conn)
	switch msg.Method {
	case foochat.MESSAGE_HELLO:
		response := foochat.Message{Method: "hello", Text: stringPtr("Hello, world!")}
		if err := encoder.Encode(response); err != nil {
			log.Printf("failed to write response: %v", err)
		}
	case foochat.MESSAGE_JOIN:
		if msg.Channel != nil && msg.Username != nil {
			server.Join(*msg.Channel, *msg.Username)
		}

	default:
		response := foochat.Message{Method: "error", Text: stringPtr("unknown method")}
		if err := encoder.Encode(response); err != nil {
			log.Printf("failed to write error response: %v", err)
		}
	}
}

func stringPtr(s string) *string {
	return &s
}

func main() {

	server := foochat.NewServer()

	// net.Listen("tcp", ":8080")
	ln, err := net.Listen("tcp", ":2666")
	if err != nil {
		panic(err)
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("failed to accept")
			continue
		}

		handleConnection(conn, server)
	}
}

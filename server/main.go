package main

import (
    "log"

    "github.com/anup-sys/tcp-messaging-server/internal/chat"
)

func main() {
	server := chat.NewServer(":8080")

	log.Println("Chat server started on :8080")

	server.Start()
}
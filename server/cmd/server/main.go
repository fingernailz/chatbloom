package main

import "github.com/fingernailz/chatbloom/internal/server"

func main() {
	server.SetUpServer().RunServer(":8080")
}

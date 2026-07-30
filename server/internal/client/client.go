package client

import (
	"github.com/fingernailz/chatbloom/internal/manager"
	"github.com/gorilla/websocket"
)

type Client struct {
	Connection *websocket.Conn
	Man        *manager.Manager
}

func NewClient(conn *websocket.Conn, man *manager.Manager) *Client {
	return &Client{
		Connection: conn,
		Man:        man,
	}
}

package client

import (
	"github.com/fingernailz/chatbloom/internal/types"
	"github.com/gorilla/websocket"
)

type Client struct {
	Connection *websocket.Conn
	Man        types.ClientManager
}

func (c Client) test() {}

func NewClient(conn *websocket.Conn, man types.ClientManager) Client {
	return Client{
		Connection: conn,
		Man:        man,
	}
}

func (c Client) Close() {
	c.Connection.Close()
}

package client

import (
	"log"

	"github.com/fingernailz/chatbloom/internal/types"
	"github.com/gorilla/websocket"
)

type Client struct {
	Connection *websocket.Conn
	Man        types.ClientManager
	egress     chan []byte
	done       chan interface{}
}

func (c Client) test() {}

func NewClient(conn *websocket.Conn, man types.ClientManager) Client {
	return Client{
		Connection: conn,
		Man:        man,
		egress:     make(chan []byte),
	}
}

func (c Client) Close() {
	c.Connection.Close()
}

func (c Client) ReadMessages() {

	defer func() {

		c.Man.RemoveClient(c)

	}()

	for {
		msgtype, pl, err := c.Connection.ReadMessage()

		if msgtype == websocket.CloseMessage {
			log.Println("User exiting")
			c.done <- true
			return
		}

		if err != nil {

			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Println("Unexcepted error")
				return
			}

		}

		//8 for close, 1 for text msgtype

		msgtype = msgtype

		c.egress <- pl

		log.Println(string(pl))
	}

}

func (c Client) WriteMessages() {
	defer func() {
		c.Man.RemoveClient(c)
	}()

	for {
		select {
		case msg, ok := <-c.egress:
			if !ok {
				if err := c.Connection.WriteMessage(websocket.CloseMessage, nil); err != nil {
					log.Println(err)
				}

				return
			}

			if err := c.Connection.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Println("error with sending messages", err)
			}

		case <-c.done:
			log.Println("Writing messages stopped")
		}
	}

}

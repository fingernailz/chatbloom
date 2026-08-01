package manager

import (
	"log"
	"net/http"
	"sync"

	"github.com/fingernailz/chatbloom/internal/client"
	"github.com/fingernailz/chatbloom/internal/types"
	"github.com/gorilla/websocket"
)

var (
	webSocketUpgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
)

type Manager struct {
	Clients types.ClientList
	sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		Clients: make(types.ClientList),
	}
}

func (m *Manager) ServerWS(w http.ResponseWriter, r *http.Request) {
	log.Println("New Connection")
	conn, err := webSocketUpgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Println(err)
		return
	}

	client := client.NewClient(conn, m)
	m.AddClient(client)

	go client.ReadMessages()
	go client.WriteMessages()
}

func (m *Manager) AddClient(cli types.Client) {

	m.Lock()
	defer m.Unlock()

	m.Clients[&cli] = true

}

func (m *Manager) RemoveClient(cli types.Client) {

	m.Lock()
	defer m.Unlock()

	if _, ok := m.Clients[&cli]; ok {
		cli.Close()
	}
}

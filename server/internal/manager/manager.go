package manager

import (
	"log"
	"net/http"
	"sync"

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
	Client  types.ClientList
	RWMutex *sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		Client: make(types.ClientList),
	}
}

func (m *Manager) ServerWS(w http.ResponseWriter, r *http.Request) {
	log.Println("New Connection")
	conn, err := webSocketUpgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Println(err)
		return
	}

	conn.Close()
}

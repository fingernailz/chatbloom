package server

import (
	"log"
	"net/http"

	"github.com/fingernailz/chatbloom/internal/manager"
)

type Server struct {
	s *http.ServeMux
}

func SetUpServer() *Server {

	man := manager.NewManager()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../room/index.html")
	})
	mux.HandleFunc("GET /ws", man.ServerWS)

	return &Server{
		s: mux,
	}
}

func (s *Server) RunServer(address string) {
	log.Println("Server running at", address)
	log.Fatal(http.ListenAndServe(address, s.s))
}

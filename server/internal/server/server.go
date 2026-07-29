package server

import (
	"log"
	"net/http"
)

type Server struct {
	s *http.ServeMux
}

func SetUpServer() *Server {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "../room/index.html")
	})

	return &Server{
		s: mux,
	}
}

func (s *Server) RunServer(address string) {
	log.Println("Server running at", address)
	log.Fatal(http.ListenAndServe(address, s.s))
}

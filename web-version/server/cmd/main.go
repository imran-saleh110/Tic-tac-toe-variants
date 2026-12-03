package main

import (
	"fmt"
	"log"
	"net/http"
)

type Server struct {
	listenAddr string
}

func (s *Server) GreetingsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, Sailor")
}

func (s *Server) WhosTurn(w http.ResponseWriter, r *http.Request) {
}

func (s *Server) WhoPlayed(w http.ResponseWriter, r *http.Request) {
}

func (s *Server) WhoTookThePosition(w http.ResponseWriter, r *http.Request) {
}

func (s *Server) AllTakenPositions(w http.ResponseWriter, r *http.Request) {
}

func main() {
	srv := &Server{
		listenAddr: ":8080",
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /server/", srv.GreetingsHandler)
	mux.HandleFunc("GET /server/turn/", srv.WhosTurn)
	mux.HandleFunc("POST /server/turn/", srv.WhoPlayed)

	mux.HandleFunc("POST /server/game/", srv.WhoTookThePosition)
	mux.HandleFunc("GET /server/game", srv.AllTakenPositions)

	log.Println("Server is starting...")
	http.ListenAndServe(srv.listenAddr, mux)
}

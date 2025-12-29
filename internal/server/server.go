package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"

	"pandaTO-gacha-bot/internal/db"
)

type Server struct {
	db     *db.DB
	static fs.FS
}

func New(database *db.DB, staticFS embed.FS) (*Server, error) {
	sub, err := fs.Sub(staticFS, "web/dist")
	if err != nil {
		return nil, fmt.Errorf("failed to get static files: %w", err)
	}
	return &Server{db: database, static: sub}, nil
}

func (s *Server) Start(port int) error {
	mux := http.NewServeMux()

	// API endpoint
	mux.HandleFunc("/api/results", s.handleResults)

	// Static files
	mux.Handle("/", http.FileServer(http.FS(s.static)))

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Server starting at http://localhost%s\n", addr)
	return http.ListenAndServe(addr, mux)
}

func (s *Server) handleResults(w http.ResponseWriter, r *http.Request) {
	results, err := s.db.GetResults()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

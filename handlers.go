package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// Server holds the store which every handler uses
type Server struct {
	store Store
}

// routes builds the API router
func (s *Server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /lists", s.handleAllLists)
	mux.HandleFunc("POST /lists", s.handleCreateList)
	mux.HandleFunc("DELETE /lists/{id}", s.handleDeleteList)
	mux.HandleFunc("GET /lists/{id}/items", s.handleItemsInList)
	mux.HandleFunc("POST /lists/{id}/items", s.handleCreateItem)
	mux.HandleFunc("DELETE /items/{id}", s.handleDeleteItem)
	return mux
}

// writeJSON sends v as JSON with the status code
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// pathID reads the ID from the requests path and turns it into a number
func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

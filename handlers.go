package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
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

// handleAllLists returns all lists from the store as JSON with status or error
func (s *Server) handleAllLists(w http.ResponseWriter, r *http.Request) {
	lists, err := s.store.AllLists(r.Context())
	if err != nil {
		http.Error(w, "Could not get lists", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, lists)
}

// handleCreateList decodes  a new list from the request body and saves it responding with appropriate status
func (s *Server) handleCreateList(w http.ResponseWriter, r *http.Request) {
	var l List
	if err := json.NewDecoder(r.Body).Decode(&l); err != nil || l.Name == "" {
		http.Error(w, "a list needs a name", http.StatusBadRequest)
		return
	}
	if l.CreatedAt == 0 {
		l.CreatedAt = time.Now().UnixMilli()
	}
	created, err := s.store.CreateList(r.Context(), l)
	if err != nil {
		http.Error(w, "could not save list", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

package main

import (
	"encoding/json"
	"net/http"
)

type (
	Handler struct {
		DB *DB
	}

	DB struct {
		HighestID int
		People    map[int]Person
	}

	Person struct {
		ID     int     `json:"id"`
		Height int     `json:"height"`
		Weight float32 `json:"weight"`
		Name   string  `json:"name"`
	}
)

func main() {
	r := http.NewServeMux()
	db := &DB{
		HighestID: 0,
		People:    make(map[int]Person),
	}
	h := &Handler{
		DB: db,
	}

	h.RegisterRoutes(r)

	http.ListenAndServe(":8080", r)
}

func (h *Handler) RegisterRoutes(r *http.ServeMux) {
	r.HandleFunc("GET /people", h.getPeople)
	r.HandleFunc("GET /people/{id}", h.getPerson)
	r.HandleFunc("POST /people", h.addPerson)
	r.HandleFunc("DELETE /people/{id}", h.deletePerson)
}

func (h *Handler) getPeople(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(h.DB.People)
}

func (h *Handler) getPerson(w http.ResponseWriter, r *http.Request) {

}
func (h *Handler) addPerson(w http.ResponseWriter, r *http.Request) {
	var person Person
	err := json.NewDecoder(r.Body).Decode(&person)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"error": "bad request",
		},
		)
		return
	}

	id := h.DB.getHighestID()
	h.DB.People[id] = person
	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]Person{
		"person": person,
	},
	)
}
func (h *Handler) deletePerson(w http.ResponseWriter, r *http.Request) {

}

func (db *DB) getHighestID() int {
	db.HighestID++
	return db.HighestID
}

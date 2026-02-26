package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
)

type (
	DB struct {
		HighestGameId int
		ActiveGames   map[int]*Game
	}

	Game struct {
		Word       string
		GameState  string
		GuessCount int
	}

	Handler struct {
		DB DB
	}

	GuessResponse struct {
		GuessStatus [5]string `json:"guess_status"`
		GameState   string    `json:"game_state"`
	}

	Guess struct {
		Word string `json:"word"`
	}
)

var words = []string{
	"adieu", "audio", "stare", "crane", "slate", "trace", "arise", "irate", "tears",
	"raise", "later", "alert", "alter", "ratio", "learn", "renal", "sonar", "store",
	"score", "shore", "plane", "pride", "flame", "brine", "grace", "blame", "stone",
	"cloud", "shard", "trend",
}

func main() {
	r := http.NewServeMux()
	h := &Handler{
		DB: DB{
			HighestGameId: 0,
			ActiveGames:   make(map[int]*Game),
		},
	}
	h.handleRoutes(r)

	server := http.Server{
		Addr:    ":8080",
		Handler: r,
	}
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}

func (h *Handler) handleRoutes(r *http.ServeMux) {
	r.HandleFunc("POST /game", h.createGame)
	r.HandleFunc("POST /game/{id}/guesses", h.checkGuess)
	r.HandleFunc("DELETE /game/{id}", h.deleteGame)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string, args ...any) {
	writeJSON(w, status, map[string]string{
		"error": fmt.Sprintf(msg, args...),
	})
}

func respondCreatedID(w http.ResponseWriter, id int) {
	writeJSON(w, http.StatusCreated, map[string]int{"id": id})
}

func (h *Handler) createGame(w http.ResponseWriter, r *http.Request) {
	id := h.DB.getID()
	word := words[rand.Intn(len(words))]
	log.Printf("created game id=%d word=%s", id, word) //
	h.DB.ActiveGames[id] = &Game{
		Word:       word,
		GuessCount: 0,
		GameState:  "ongoing",
	}

	respondCreatedID(w, id)
}

func (h *Handler) checkGuess(w http.ResponseWriter, r *http.Request) {
	gameID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid game id: %v", err)
		return
	}

	game, ok := h.DB.ActiveGames[gameID]
	if !ok {
		writeError(w, http.StatusNotFound, "no active game with id: %d", gameID)
		return
	}

	if game.GameState != "ongoing" {
		writeError(w, http.StatusConflict,
			"game already finished with state: %s", game.GameState)
		return
	}

	var guess Guess
	if err := json.NewDecoder(r.Body).Decode(&guess); err != nil {
		writeError(w, http.StatusBadRequest, "could not decode json: %v", err)
		return
	}

	guess.Word = strings.ToLower(strings.TrimSpace(guess.Word))
	if len(guess.Word) != 5 {
		writeError(w, http.StatusBadRequest, "word must be exactly 5 letters")
		return
	}

	var status [5]string
	counts := make(map[byte]int, 5)

	for i := range 5 {
		counts[game.Word[i]]++
	}

	var correctCount int
	for i := range 5 {
		if guess.Word[i] == game.Word[i] {
			counts[guess.Word[i]]--
			correctCount++
			status[i] = "correct"
		}
	}

	for i := range 5 {
		if status[i] == "correct" {
			continue
		}

		c := guess.Word[i]
		if counts[c] > 0 {
			status[i] = "present"
			counts[c]--
			continue
		}

		status[i] = "absent"
	}

	if correctCount == 5 {
		game.GameState = "won"
	} else if game.GuessCount >= 4 {
		game.GameState = "lost"
	} else {
		game.GameState = "ongoing"
	}

	game.GuessCount++
	writeJSON(w, http.StatusOK, GuessResponse{
		GuessStatus: status,
		GameState:   game.GameState,
	})
}

func (h *Handler) deleteGame(w http.ResponseWriter, r *http.Request) {
	gameID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid game id: %v", err)
		return
	}

	if _, ok := h.DB.ActiveGames[gameID]; !ok {
		writeError(w, http.StatusNotFound, "no active game with id: %d", gameID)
		return
	}

	delete(h.DB.ActiveGames, gameID)
	w.WriteHeader(http.StatusNoContent)
}

func (db *DB) getID() int {
	db.HighestGameId++
	return db.HighestGameId
}

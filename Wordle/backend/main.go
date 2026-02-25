package main

import (
	"encoding/json"
	"fmt"
	"net/http"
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

// Requirements:
// - Create a ServeMux.
// - Initialize a Handler with DB{HighestGameId: 0, ActiveGames: make(map[int]any)}.
// - Register routes by calling handleRoutes.
// - Start an HTTP server on :8080 with the ServeMux.
func main() {
	panic("TODO: implement")
}

func (db *DB) getID() int {
	db.HighestGameId += 1
	return db.HighestGameId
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

// Requirements:
// - Register routes:
//   - POST /game -> h.createGame
//   - POST /game/{id}/guesses -> h.checkGuess
//   - DELETE /game/{id} -> h.deleteGame
func (h *Handler) handleRoutes(r *http.ServeMux) {
	panic("TODO: implement")
}

// Requirements:
// - Create a new game id using db.getID().
// - Choose a random word from words.
// - Store an entry in DB.ActiveGames with:
//   - Word (the chosen word), GuessCount (0), GameState ("ongoing").
//
// - Respond with 201 JSON {"id": <game id>}.
func (h *Handler) createGame(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement")
}

// Requirements:
//   - Path param: {id} is the game id (integer).
//   - Body JSON: {"word": "abcde"} (case-insensitive, trim spaces).
//   - Validate: id is integer, game exists, game state is "ongoing", word length is 5.
//   - Response on success (200):
//     {
//     "guess_status": ["correct|present|absent", ... 5 items],
//     "game_state": "ongoing|won|lost"
//     }
//   - Update game state:
//   - "won" if all letters correct.
//   - "lost" if this was the 5th guess (GuessCount >= 4 before increment).
//   - otherwise "ongoing".
//   - Increment GuessCount after processing the guess.
//   - Errors:
//   - 400 invalid id or invalid JSON or word length != 5.
//   - 404 no active game with that id.
//   - 409 game already finished.

// HINTS:
// - path params are always read as a string so you will need to convert the id to an int
func (h *Handler) checkGuess(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement")
}

// Requirements:
// - Path param: {id} is the game id (integer).
// - If the game does not exist, respond 404.
// - On success, delete the game from DB.ActiveGames and respond 204 No Content.
// - If id is invalid, respond 400.
func (h *Handler) deleteGame(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implement")
}

// Requirements:
// - Increment HighestGameId and return the new value.

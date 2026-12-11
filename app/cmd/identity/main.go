package main

import (
	"net/http"
	"strings"
	"time"

	"performance-lab-api/internal/platform"
)

type user struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Segment string `json:"segment"`
}

type loginRequest struct {
	UserID string `json:"user_id"`
}

var users = map[string]user{
	"u1001": {ID: "u1001", Name: "Asha Rao", Email: "asha@example.test", Segment: "standard"},
	"u1002": {ID: "u1002", Name: "Dev Mehta", Email: "dev@example.test", Segment: "premium"},
	"u1003": {ID: "u1003", Name: "Mira Sen", Email: "mira@example.test", Segment: "standard"},
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", platform.HealthHandler("identity-service"))
	mux.HandleFunc("/users/", getUser)
	mux.HandleFunc("/users", listUsers)
	mux.HandleFunc("/auth/login", login)

	platform.StartServer("identity-service", platform.Env("PORT", ":8081"), mux)
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodGet) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "IDENTITY_DELAY_MS")

	result := make([]user, 0, len(users))
	for _, current := range users {
		result = append(result, current)
	}
	platform.WriteJSON(w, http.StatusOK, result)
}

func getUser(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodGet) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "IDENTITY_DELAY_MS")

	id := strings.TrimPrefix(r.URL.Path, "/users/")
	current, ok := users[id]
	if !ok {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	platform.WriteJSON(w, http.StatusOK, current)
}

func login(w http.ResponseWriter, r *http.Request) {
	if !platform.RequireMethod(w, r, http.MethodPost) {
		return
	}
	platform.DelayFromQueryOrEnv(r, "IDENTITY_LOGIN_DELAY_MS")

	var request loginRequest
	if err := platform.ReadJSON(r, &request); err != nil {
		http.Error(w, "invalid login request", http.StatusBadRequest)
		return
	}
	if request.UserID == "" {
		request.UserID = "u1001"
	}

	current, ok := users[request.UserID]
	if !ok {
		http.Error(w, "invalid user", http.StatusUnauthorized)
		return
	}

	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"token":      "perf-lab-token-" + current.ID,
		"user":       current,
		"expires_at": time.Now().UTC().Add(30 * time.Minute),
	})
}

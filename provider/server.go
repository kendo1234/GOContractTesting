package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

var users = map[int]User{
	1: {ID: 1, Name: "Alice", Role: "admin"},
	2: {ID: 2, Name: "Bob", Role: "member"},
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/users/") {
		idStr := strings.TrimPrefix(r.URL.Path, "/users/")
		id, err := strconv.Atoi(idStr)
		if err != nil || users[id].ID == 0 {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "user not found"})
			return
		}
		json.NewEncoder(w).Encode(users[id])
		return
	}

	if r.Method == http.MethodGet && r.URL.Path == "/users" {
		list := make([]User, 0, len(users))
		for _, u := range users {
			list = append(list, u)
		}
		json.NewEncoder(w).Encode(list)
		return
	}

	w.WriteHeader(http.StatusMethodNotAllowed)
}

// NewServer returns an http.Server bound to port. Use port 0 to let the OS
// pick a free port (useful in tests with net.Listen then Serve).
func NewServer(port int) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/users/", usersHandler)
	mux.HandleFunc("/users", usersHandler)
	return &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: mux,
	}
}

func main() {
	srv := NewServer(8080)
	fmt.Println("Provider listening on :8080")
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}
}

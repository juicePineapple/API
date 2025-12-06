package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

// User represents the data structure for our JSON response
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

var (
	users []User
	mu    sync.Mutex // Mutex to ensure thread safety if we added writes later
)

// init loads some dummy data
func init() {
	users = []User{
		{ID: 1, Name: "Alice Smith", Email: "alice@example.com", Role: "Admin"},
		{ID: 2, Name: "Bob Jones", Email: "bob@example.com", Role: "Editor"},
		{ID: 3, Name: "Charlie Brown", Email: "charlie@example.com", Role: "Viewer"},
	}
}

// getUsersHandler handles GET requests to /users
func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	// Set header to application/json
	w.Header().Set("Content-Type", "application/json")

	// Lock the data (good practice even for reads in high concurrency)
	mu.Lock()
	defer mu.Unlock()

	// Encode the users slice to JSON and write to response
	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// homeHandler handles the root path
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "Welcome to the Go API! Visit /users to see data.")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/users", getUsersHandler)

	fmt.Println("Server starting on port :8080...")
	// Start the server
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

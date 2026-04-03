package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var (
	mu     sync.Mutex
	users  = []User{}
	nextID = 1
)

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func ListUsers(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var u User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		err = fmt.Errorf("decode create user request: %w", &ValidationError{Field: "body", Msg: "invalid JSON payload"})
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := validateUser(u); err != nil {
		if errors.Is(err, ErrInvalidUser) {
			var validationErr *ValidationError
			if errors.As(err, &validationErr) {
				http.Error(w, validationErr.Error(), http.StatusBadRequest)
				return
			}

			http.Error(w, "invalid user input", http.StatusBadRequest)
			return
		}

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	mu.Lock()
	u.ID = nextID
	nextID++
	users = append(users, u)
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(u)
}

func validateUser(u User) error {
	if u.Name == "" {
		return fmt.Errorf("validate create user payload: %w", &ValidationError{Field: "name", Msg: "is required"})
	}

	if u.Email == "" {
		return fmt.Errorf("validate create user payload: %w", &ValidationError{Field: "email", Msg: "is required"})
	}

	return nil
}

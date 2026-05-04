package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEnrichUsers_EmptyList(t *testing.T) {
	mu.Lock()
	savedUsers := users
	users = []User{}
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		users = savedUsers
		mu.Unlock()
	})

	r := httptest.NewRequest(http.MethodGet, "/users/enriched", nil)
	w := httptest.NewRecorder()

	EnrichUsers(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var result []EnrichedUser
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty list, got %d items", len(result))
	}
}

func TestEnrichUsers_ReturnsEnrichedScores(t *testing.T) {
	mu.Lock()
	savedUsers := users
	users = []User{
		{ID: 1, Name: "Alice", Email: "alice@example.com"},
		{ID: 2, Name: "Bob", Email: "bob@example.com"},
		{ID: 3, Name: "Carol", Email: "carol@example.com"},
	}
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		users = savedUsers
		mu.Unlock()
	})

	r := httptest.NewRequest(http.MethodGet, "/users/enriched", nil)
	w := httptest.NewRecorder()

	EnrichUsers(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var result []EnrichedUser
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(result) != 3 {
		t.Fatalf("expected 3 enriched users, got %d", len(result))
	}
	for _, eu := range result {
		if eu.Score < 1 || eu.Score > 100 {
			t.Errorf("user %d: score %d is outside expected range [1, 100]", eu.ID, eu.Score)
		}
	}
}

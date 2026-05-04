package handler

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"time"

	"training-api/internal/pipeline"
)

type EnrichedUser struct {
	User
	Score int `json:"score"`
}

// EnrichUsers demonstrates the fan-out / fan-in pipeline pattern.
//
// It takes a snapshot of the current user list, fans the users out to 3 worker
// goroutines that each simulate an external enrichment call (adding a score), then
// fans the results back in to a single channel before returning the enriched list.
func EnrichUsers(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	snapshot := make([]User, len(users))
	copy(snapshot, users)
	mu.Unlock()

	ctx := r.Context()

	// Buffered so the sender never blocks regardless of worker pace.
	in := make(chan User, len(snapshot))
	for _, u := range snapshot {
		in <- u
	}
	close(in)

	// Fan-out: 3 workers consume from the same input channel concurrently.
	workerChannels := pipeline.FanOut(ctx, in, 3, enrichUser)

	// Fan-in: merge all 3 worker output channels into one stream.
	results := pipeline.FanIn(ctx, workerChannels...)

	enriched := make([]EnrichedUser, 0, len(snapshot))
	for eu := range results {
		enriched = append(enriched, eu)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(enriched)
}

// enrichUser simulates a slow external call (e.g. a scoring service).
// The random sleep makes the concurrency benefit observable: without fan-out,
// enriching N users would take N * sleep; with 3 workers it takes ~N/3 * sleep.
func enrichUser(ctx context.Context, u User) EnrichedUser {
	delay := time.Duration(rand.IntN(40)+10) * time.Millisecond
	select {
	case <-ctx.Done():
		return EnrichedUser{User: u}
	case <-time.After(delay):
	}
	return EnrichedUser{User: u, Score: rand.IntN(100) + 1}
}

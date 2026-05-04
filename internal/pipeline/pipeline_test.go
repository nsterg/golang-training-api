package pipeline_test

import (
	"context"
	"sort"
	"testing"
	"time"

	"training-api/internal/pipeline"
)

func TestFanOutFanIn_ProcessesAllItems(t *testing.T) {
	ctx := context.Background()

	input := []int{1, 2, 3, 4, 5, 6}
	in := make(chan int, len(input))
	for _, v := range input {
		in <- v
	}
	close(in)

	// Fan-out to 3 workers that double each number.
	workerChans := pipeline.FanOut(ctx, in, 3, func(_ context.Context, n int) int {
		return n * 2
	})

	// Fan-in all worker results into one stream.
	results := pipeline.FanIn(ctx, workerChans...)

	var got []int
	for v := range results {
		got = append(got, v)
	}
	sort.Ints(got)

	want := []int{2, 4, 6, 8, 10, 12}
	if len(got) != len(want) {
		t.Fatalf("got %d results, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: got %d, want %d", i, got[i], want[i])
		}
	}
}

func TestFanOut_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel before any work is done

	in := make(chan int)
	close(in)

	workerChans := pipeline.FanOut(ctx, in, 3, func(_ context.Context, n int) int {
		return n
	})
	out := pipeline.FanIn(ctx, workerChans...)

	// Output channel must close cleanly with no results.
	var count int
	for range out {
		count++
	}
	if count != 0 {
		t.Errorf("expected 0 results after cancellation, got %d", count)
	}
}

// TestCollectOrdered_PreservesInputOrder is the key test for the ordering problem.
// Workers are given deliberately skewed delays so they finish out of sequence:
// item 0 sleeps longest, item 4 sleeps shortest — without ordering, the output
// would arrive roughly [4,3,2,1,0]. CollectOrdered must always return [0,1,2,3,4].
func TestCollectOrdered_PreservesInputOrder(t *testing.T) {
	ctx := context.Background()

	delays := []time.Duration{50, 40, 30, 20, 10}
	input := []string{"first", "second", "third", "fourth", "fifth"}

	in := make(chan string, len(input))
	for _, s := range input {
		in <- s
	}
	close(in)

	workerChans := pipeline.FanOutIndexed(ctx, in, 5, func(_ context.Context, s string) string {
		// Each item sleeps proportional to its index — item 0 finishes last.
		idx := 0
		for i, v := range input {
			if v == s {
				idx = i
				break
			}
		}
		time.Sleep(delays[idx])
		return s
	})

	got := pipeline.CollectOrdered(ctx, workerChans...)

	if len(got) != len(input) {
		t.Fatalf("got %d results, want %d", len(got), len(input))
	}
	for i, want := range input {
		if got[i] != want {
			t.Errorf("position %d: got %q, want %q — order was not preserved", i, got[i], want)
		}
	}
}

func TestFanIn_MergesMultipleChannels(t *testing.T) {
	ctx := context.Background()

	// Create three channels that each send two values.
	makeFilledChan := func(vals ...int) <-chan int {
		ch := make(chan int, len(vals))
		for _, v := range vals {
			ch <- v
		}
		close(ch)
		return ch
	}

	out := pipeline.FanIn(ctx,
		makeFilledChan(1, 2),
		makeFilledChan(3, 4),
		makeFilledChan(5, 6),
	)

	var got []int
	for v := range out {
		got = append(got, v)
	}
	sort.Ints(got)

	want := []int{1, 2, 3, 4, 5, 6}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: got %d, want %d", i, got[i], want[i])
		}
	}
}

package pipeline

import (
	"context"
	"sort"
	"sync"
)

// FanOut distributes work from a single input channel across numWorkers goroutines.
// Each worker applies fn to every item it receives and sends the result to its own
// output channel. All output channels are closed once the input channel is drained.
//
// The caller should close the input channel to signal that no more work is coming.
// If ctx is cancelled, workers stop reading and their channels are closed early.
func FanOut[In, Out any](ctx context.Context, in <-chan In, numWorkers int, fn func(context.Context, In) Out) []<-chan Out {
	channels := make([]<-chan Out, numWorkers)
	for i := range numWorkers {
		ch := make(chan Out)
		channels[i] = ch
		go func() {
			defer close(ch)
			for item := range in {
				select {
				case <-ctx.Done():
					return
				case ch <- fn(ctx, item):
				}
			}
		}()
	}
	return channels
}

// FanIn merges multiple input channels into a single output channel.
// The output channel is closed once all input channels are drained and closed,
// or when ctx is cancelled.
func FanIn[T any](ctx context.Context, channels ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan T) {
			defer wg.Done()
			for item := range c {
				select {
				case <-ctx.Done():
					return
				case out <- item:
				}
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// Indexed wraps a value with its original position in the input sequence.
// Workers carry Seq through unchanged so results can be reassembled in order.
type Indexed[T any] struct {
	Seq   int
	Value T
}

// FanOutIndexed is like FanOut but tags each item with its sequence number before
// dispatching it to workers. Pair with CollectOrdered to get results in input order.
func FanOutIndexed[In, Out any](ctx context.Context, in <-chan In, numWorkers int, fn func(context.Context, In) Out) []<-chan Indexed[Out] {
	// A sequencer goroutine wraps each incoming item with its position.
	indexed := make(chan Indexed[In])
	go func() {
		defer close(indexed)
		seq := 0
		for item := range in {
			select {
			case <-ctx.Done():
				return
			case indexed <- Indexed[In]{Seq: seq, Value: item}:
				seq++
			}
		}
	}()

	// Reuse FanOut: workers receive Indexed[In], preserve Seq, produce Indexed[Out].
	return FanOut(ctx, indexed, numWorkers, func(ctx context.Context, item Indexed[In]) Indexed[Out] {
		return Indexed[Out]{Seq: item.Seq, Value: fn(ctx, item.Value)}
	})
}

// CollectOrdered drains all channels (merging via FanIn), then sorts by sequence
// number and returns a plain slice in the original input order.
//
// Unlike FanIn, this buffers all results before returning — use it when order
// matters more than streaming the first result as soon as it's ready.
func CollectOrdered[T any](ctx context.Context, channels ...<-chan Indexed[T]) []T {
	merged := FanIn(ctx, channels...)

	var results []Indexed[T]
	for item := range merged {
		results = append(results, item)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Seq < results[j].Seq
	})

	out := make([]T, len(results))
	for i, r := range results {
		out[i] = r.Value
	}
	return out
}

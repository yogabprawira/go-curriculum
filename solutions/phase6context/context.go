// Package phase6context — Phase 6 solutions.
package phase6context

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// The shape of every cancellable operation in Go: select the real work against
// ctx.Done(). time.After allocates a timer that lives until it fires; for a hot
// path use time.NewTimer and defer timer.Stop().
func Fetch(ctx context.Context, d time.Duration) (string, error) {
	select {
	case <-time.After(d):
		return "ok", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// The buffer of 1 is the important detail: on timeout this function returns and
// nobody ever receives, so an unbuffered send would block f's goroutine forever
// — a leak per timed-out call.
func DoWithTimeout(d time.Duration, f func() error) error {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- f() }()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Check ctx BEFORE each attempt, not only after: a caller who cancels up front
// expects zero work to happen. A real implementation would also back off
// exponentially with jitter between attempts.
func Retry(ctx context.Context, attempts int, f func() error) error {
	if attempts < 1 {
		attempts = 1
	}
	var err error
	for range attempts {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err = f(); err == nil {
			return nil
		}
	}
	return fmt.Errorf("after %d attempts: %w", attempts, err)
}

// errgroup in miniature. Two details carry the weight:
//   - the child context is cancelled on the first error, so siblings unblock;
//   - sync.Once keeps the FIRST error, so the cascade of context.Canceled
//     errors the siblings then return cannot overwrite the real cause.
func RunAll(ctx context.Context, fns []func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg    sync.WaitGroup
		once  sync.Once
		first error
	)
	wg.Add(len(fns))
	for _, fn := range fns {
		go func(fn func(context.Context) error) {
			defer wg.Done()
			if err := fn(ctx); err != nil {
				once.Do(func() {
					first = err
					cancel()
				})
			}
		}(fn)
	}
	wg.Wait()
	return first
}

// defer close(out) runs on every exit path, including the cancelled one, so no
// consumer is left ranging over a channel that will never close.
func Producer(ctx context.Context, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// A stage owns its output channel: it creates it, writes it, closes it. Note
// the send is inside a select — if the consumer goes away, ctx.Done() releases
// this goroutine instead of parking it forever.
func Squares(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			select {
			case out <- v * v:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// A buffered channel used as a counting semaphore: at most `limit` tokens exist,
// so at most `limit` goroutines are inside f. Results are index-aligned and
// need no lock, since each index has exactly one writer.
func BoundedParallel(items []int, limit int, f func(int) int) []int {
	if limit < 1 {
		limit = 1
	}
	results := make([]int, len(items))
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	wg.Add(len(items))
	for i, item := range items {
		sem <- struct{}{}
		go func(i, item int) {
			defer wg.Done()
			defer func() { <-sem }()
			results[i] = f(item)
		}(i, item)
	}
	wg.Wait()
	return results
}

type AtomicCounter struct {
	n atomic.Int64
}

// atomic.Int64 (Go 1.19+) over the old atomic.AddInt64(&x, 1): the value cannot
// be read non-atomically by mistake, and it is 64-bit aligned on 32-bit platforms.
func (c *AtomicCounter) Add(delta int64) int64 { return c.n.Add(delta) }
func (c *AtomicCounter) Load() int64           { return c.n.Load() }

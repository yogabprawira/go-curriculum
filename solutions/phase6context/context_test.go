package phase6context

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestFetch(t *testing.T) {
	got, err := Fetch(context.Background(), 5*time.Millisecond)
	if err != nil || got != "ok" {
		t.Fatalf("Fetch = (%q,%v), want (\"ok\",nil)", got, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := Fetch(ctx, 5*time.Second); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Fetch took %v; it must abandon the work, not wait it out", elapsed)
	}

	cctx, ccancel := context.WithCancel(context.Background())
	ccancel()
	if _, err := Fetch(cctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestDoWithTimeout(t *testing.T) {
	if err := DoWithTimeout(time.Second, func() error { return nil }); err != nil {
		t.Errorf("fast success returned %v", err)
	}
	boom := errors.New("boom")
	if err := DoWithTimeout(time.Second, func() error { return boom }); !errors.Is(err, boom) {
		t.Errorf("err = %v, want boom", err)
	}
	err := DoWithTimeout(5*time.Millisecond, func() error {
		time.Sleep(200 * time.Millisecond)
		return nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
}

func TestRetry(t *testing.T) {
	calls := 0
	err := Retry(context.Background(), 5, func() error {
		calls++
		if calls < 3 {
			return errors.New("flaky")
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Errorf("Retry = %v after %d calls, want nil after 3", err, calls)
	}

	boom := errors.New("boom")
	calls = 0
	err = Retry(context.Background(), 3, func() error { calls++; return boom })
	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want it to wrap boom", err)
	}
	if calls != 3 {
		t.Errorf("f called %d times, want 3", calls)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls = 0
	if err := Retry(ctx, 10, func() error { calls++; return boom }); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if calls > 1 {
		t.Errorf("f called %d times on a cancelled context, want at most 1", calls)
	}
}

func TestRunAll(t *testing.T) {
	if err := RunAll(context.Background(), []func(context.Context) error{
		func(context.Context) error { return nil },
		func(context.Context) error { return nil },
	}); err != nil {
		t.Errorf("RunAll(all ok) = %v, want nil", err)
	}

	boom := errors.New("boom")
	started := make(chan struct{})
	err := RunAll(context.Background(), []func(context.Context) error{
		func(context.Context) error { <-started; return boom },
		func(ctx context.Context) error { close(started); <-ctx.Done(); return ctx.Err() },
	})
	if !errors.Is(err, boom) {
		t.Errorf("RunAll = %v, want boom — siblings must be cancelled and their errors ignored", err)
	}
	if err := RunAll(context.Background(), nil); err != nil {
		t.Errorf("RunAll(nil) = %v, want nil", err)
	}
}

func TestProducerAndSquares(t *testing.T) {
	ctx := context.Background()
	var got []int
	for v := range Squares(ctx, Producer(ctx, 4)) {
		got = append(got, v)
	}
	if !reflect.DeepEqual(got, []int{1, 4, 9, 16}) {
		t.Errorf("pipeline = %v, want [1 4 9 16]", got)
	}

	cctx, cancel := context.WithCancel(context.Background())
	ch := Producer(cctx, 1_000_000)
	<-ch
	cancel()
	// Draining must terminate: the producer sees ctx.Done and closes the channel.
	done := make(chan struct{})
	go func() {
		for range ch {
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Producer did not stop after cancellation — goroutine leak")
	}
}

func TestBoundedParallel(t *testing.T) {
	var live, peak AtomicCounter
	var mu sync.Mutex
	items := make([]int, 50)
	for i := range items {
		items[i] = i
	}
	got := BoundedParallel(items, 4, func(n int) int {
		cur := live.Add(1)
		mu.Lock()
		if cur > peak.Load() {
			peak.Add(cur - peak.Load())
		}
		mu.Unlock()
		time.Sleep(time.Millisecond)
		live.Add(-1)
		return n * 2
	})
	for i, v := range got {
		if v != i*2 {
			t.Fatalf("got[%d] = %d, want %d", i, v, i*2)
		}
	}
	if p := peak.Load(); p > 4 {
		t.Errorf("peak concurrency = %d, want at most 4", p)
	}
	if got := BoundedParallel(nil, 4, func(n int) int { return n }); len(got) != 0 {
		t.Errorf("BoundedParallel(nil) = %v, want empty", got)
	}
}

func TestAtomicCounter(t *testing.T) {
	var c AtomicCounter
	var wg sync.WaitGroup
	for range 500 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Add(2)
		}()
	}
	wg.Wait()
	if c.Load() != 1000 {
		t.Errorf("Load = %d, want 1000", c.Load())
	}
}

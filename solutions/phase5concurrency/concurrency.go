// Package phase5concurrency — Phase 5 solutions.
package phase5concurrency

import "sync"

// The producer owns the channel and closes it, so the consumer's `for range`
// terminates. Returning a receive-only <-chan int stops callers from closing or
// sending — direction in the type is free documentation and free enforcement.
func Gen(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			out <- i
		}
	}()
	return out
}

func SumChan(ch <-chan int) int {
	total := 0
	for v := range ch {
		total += v
	}
	return total
}

// Note what this does NOT do: abandon the producer. Gen's goroutine is still
// blocked sending value n+1 and leaks. In real pipelines you pass a done/ctx
// channel so producers can quit — that is Phase 6.
func TakeN(ch <-chan int, n int) []int {
	out := make([]int, 0, n)
	for range n {
		v, ok := <-ch
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

// The comma-ok receive is the only way to distinguish "the sender sent 0" from
// "the channel is closed".
func RecvClosed(ch chan int) (v int, ok bool) {
	v, ok = <-ch
	return v, ok
}

// The standard fan-in: N forwarding goroutines + one closer. wg.Add happens
// before any goroutine starts, and close(out) happens after wg.Wait, so the
// output is closed exactly once and only when nothing can still send.
func FanIn(chans ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	wg.Add(len(chans))
	for _, c := range chans {
		go func(c <-chan int) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(c)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// Index-aligned results with no mutex: each worker writes results[i] for a
// distinct i, so there is no shared memory to guard. The jobs channel carries
// indices, which is cheaper than one goroutine per job when jobs is large.
func WorkerPool(jobs []int, workers int, f func(int) int) []int {
	if workers < 1 {
		workers = 1
	}
	results := make([]int, len(jobs))
	idx := make(chan int)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for i := range idx {
				results[i] = f(jobs[i])
			}
		}()
	}
	for i := range jobs {
		idx <- i
	}
	close(idx)
	wg.Wait()
	return results
}

// A nil channel case in a select is never ready — which is how you disable a
// case at run time instead of restructuring the loop.
func FirstOf(a, b <-chan string) string {
	select {
	case v := <-a:
		return v
	case v := <-b:
		return v
	}
}

type SafeCounter struct {
	mu sync.Mutex
	n  int
}

// defer Unlock costs a few nanoseconds and survives every early return and
// panic. Use it unless a benchmark proves otherwise.
func (c *SafeCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// Reading without the lock while another goroutine writes is UB, not "probably
// fine": the compiler may cache the value in a register indefinitely.
func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

type SafeMap struct {
	mu sync.RWMutex
	m  map[string]int
}

// Lazy allocation keeps the zero value usable. Note the full write lock: RLock
// would let two goroutines allocate two maps.
func (s *SafeMap) Set(k string, v int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = make(map[string]int)
	}
	s.m[k] = v
}

// RLock allows concurrent readers. Worth it only when reads dominate — RWMutex
// is measurably slower than Mutex under write-heavy load.
func (s *SafeMap) Get(k string) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[k]
	return v, ok
}

func (s *SafeMap) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.m)
}

type Loader struct {
	once  sync.Once
	calls int
	value int
}

// Once.Do blocks every other caller until the first one's function returns, so
// nobody ever observes a half-initialised value. A `if !inited` check would
// race and could run the body twice.
func (l *Loader) Load() int {
	l.once.Do(func() {
		l.calls++
		l.value = 42
	})
	return l.value
}

func (l *Loader) Calls() int { return l.calls }

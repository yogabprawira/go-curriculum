// Package phase5concurrency — Phase 5: goroutines, channels, select, sync.
//
// Read first: "Go Concurrency Patterns: Pipelines and cancellation" and
// "Share Memory By Communicating" on the Go blog.
//
// Rules that will save you:
//   - The sender closes a channel. Never the receiver. Closing twice panics.
//   - A nil channel blocks forever; a closed one yields zero values immediately.
//   - Don't start a goroutine without knowing how it stops.
//   - If you can't explain the happens-before edge, you have a data race.
//
// Run this phase with the race detector — always, for concurrency code:
//
//	go test -race ./phase5concurrency
package phase5concurrency

import "sync"

// Gen returns a channel that yields 1..n and is then closed.
// The producing goroutine must close it, so `for range` on the result terminates.
func Gen(n int) <-chan int {
	panic("TODO: implement Gen")
}

// SumChan drains ch until it is closed and returns the total.
// `for v := range ch` is the idiom; it ends when the channel closes.
func SumChan(ch <-chan int) int {
	panic("TODO: implement SumChan")
}

// TakeN returns the first n values from ch, or fewer if it closes early.
func TakeN(ch <-chan int, n int) []int {
	panic("TODO: implement TakeN")
}

// RecvClosed does one comma-ok receive: v is the value, ok is false once the
// channel is closed AND drained. Receiving from a closed channel never blocks
// and never panics — it hands back the zero value forever.
func RecvClosed(ch chan int) (v int, ok bool) {
	panic("TODO: implement RecvClosed")
}

// FanIn merges several channels into one, closed after every input is drained.
// Use a sync.WaitGroup: one goroutine per input, plus one goroutine that waits
// and then closes the output. Closing from inside a worker would panic on the
// second close.
func FanIn(chans ...<-chan int) <-chan int {
	panic("TODO: implement FanIn")
}

// WorkerPool applies f to every job using at most `workers` goroutines.
// Results must be index-aligned with jobs — so write to results[i] from the
// worker, which is race-free because each index is touched by exactly one
// goroutine. workers <= 0 means one worker.
func WorkerPool(jobs []int, workers int, f func(int) int) []int {
	panic("TODO: implement WorkerPool")
}

// FirstOf returns whichever of a or b delivers first. Use select.
// (select with several ready cases picks one at random — that is deliberate,
// so a hot channel cannot starve a quiet one.)
func FirstOf(a, b <-chan string) string {
	panic("TODO: implement FirstOf")
}

// SafeCounter is a counter safe for concurrent use.
// Embed nothing; keep the mutex unexported and next to the data it guards.
type SafeCounter struct {
	mu sync.Mutex
	n  int
}

// Inc adds one. Take the lock, defer the unlock, keep the critical section tiny.
func (c *SafeCounter) Inc() {
	panic("TODO: implement SafeCounter.Inc")
}

// Value reads the count. Reads need the lock too — an unsynchronised read
// alongside a write is a data race even if you "only read".
func (c *SafeCounter) Value() int {
	panic("TODO: implement SafeCounter.Value")
}

// SafeMap guards a map with an RWMutex: many concurrent readers, one writer.
// Its zero value must be usable, so allocate the map lazily in Set.
type SafeMap struct {
	mu sync.RWMutex
	m  map[string]int
}

// Set stores a value (write lock).
func (s *SafeMap) Set(k string, v int) {
	panic("TODO: implement SafeMap.Set")
}

// Get reads a value (read lock — RLock/RUnlock, not Lock).
func (s *SafeMap) Get(k string) (int, bool) {
	panic("TODO: implement SafeMap.Get")
}

// Len reports the size (read lock).
func (s *SafeMap) Len() int {
	panic("TODO: implement SafeMap.Len")
}

// Loader runs its expensive setup exactly once, no matter how many goroutines
// ask for it concurrently. sync.Once is the tool; a bool flag is a data race.
type Loader struct {
	once  sync.Once
	calls int
	value int
}

// Load returns 42, running the initialisation body only on the first call.
// Increment calls inside the Once body so the test can prove it ran once.
func (l *Loader) Load() int {
	panic("TODO: implement Loader.Load")
}

// Calls reports how many times the initialisation body actually ran.
func (l *Loader) Calls() int {
	panic("TODO: implement Loader.Calls")
}

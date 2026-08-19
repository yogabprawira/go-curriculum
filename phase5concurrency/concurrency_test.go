package phase5concurrency

import (
	"reflect"
	"sync"
	"testing"
)

func TestGenAndSum(t *testing.T) {
	if got := SumChan(Gen(4)); got != 10 {
		t.Errorf("SumChan(Gen(4)) = %d, want 10", got)
	}
	if got := SumChan(Gen(0)); got != 0 {
		t.Errorf("SumChan(Gen(0)) = %d, want 0 (and it must not deadlock)", got)
	}
	var got []int
	for v := range Gen(3) {
		got = append(got, v)
	}
	if !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("range over Gen(3) = %v, want [1 2 3] — did you close the channel?", got)
	}
}

func TestTakeN(t *testing.T) {
	if got := TakeN(Gen(10), 3); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("TakeN = %v, want [1 2 3]", got)
	}
	if got := TakeN(Gen(2), 5); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Errorf("TakeN past the close = %v, want [1 2]", got)
	}
}

func TestRecvClosed(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 7
	if v, ok := RecvClosed(ch); v != 7 || !ok {
		t.Errorf("RecvClosed = (%d,%v), want (7,true)", v, ok)
	}
	close(ch)
	if v, ok := RecvClosed(ch); v != 0 || ok {
		t.Errorf("RecvClosed on closed = (%d,%v), want (0,false)", v, ok)
	}
}

func TestFanIn(t *testing.T) {
	total := 0
	count := 0
	for v := range FanIn(Gen(3), Gen(4), Gen(5)) {
		total += v
		count++
	}
	if count != 12 || total != 6+10+15 {
		t.Errorf("FanIn delivered %d values totalling %d, want 12 and 31", count, total)
	}
	if _, ok := <-FanIn(); ok {
		t.Error("FanIn() with no inputs must return a closed channel, not block")
	}
}

func TestWorkerPool(t *testing.T) {
	jobs := []int{1, 2, 3, 4, 5, 6, 7}
	got := WorkerPool(jobs, 3, func(n int) int { return n * n })
	want := []int{1, 4, 9, 16, 25, 36, 49}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("WorkerPool = %v, want %v (results must stay index-aligned)", got, want)
	}
	if got := WorkerPool(jobs, 0, func(n int) int { return n }); !reflect.DeepEqual(got, jobs) {
		t.Errorf("WorkerPool with 0 workers = %v, want %v", got, jobs)
	}
	if got := WorkerPool(nil, 4, func(n int) int { return n }); len(got) != 0 {
		t.Errorf("WorkerPool(nil) = %v, want empty", got)
	}
}

func TestFirstOf(t *testing.T) {
	a := make(chan string, 1)
	b := make(chan string, 1)
	a <- "alpha"
	if got := FirstOf(a, b); got != "alpha" {
		t.Errorf("FirstOf = %q, want \"alpha\"", got)
	}
	b <- "beta"
	if got := FirstOf(nil, b); got != "beta" {
		t.Errorf("FirstOf with a nil channel = %q, want \"beta\" (nil blocks forever)", got)
	}
}

func TestSafeCounter(t *testing.T) {
	var c SafeCounter
	var wg sync.WaitGroup
	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()
	if c.Value() != 1000 {
		t.Errorf("Value = %d, want 1000 (run with -race)", c.Value())
	}
}

func TestSafeMap(t *testing.T) {
	var m SafeMap // zero value must work
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Set("k", i)
			m.Get("k")
		}()
	}
	wg.Wait()
	if m.Len() != 1 {
		t.Errorf("Len = %d, want 1", m.Len())
	}
	if _, ok := m.Get("missing"); ok {
		t.Error("Get on a missing key must report ok=false")
	}
}

func TestLoaderOnce(t *testing.T) {
	var l Loader
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if v := l.Load(); v != 42 {
				t.Errorf("Load = %d, want 42", v)
			}
		}()
	}
	wg.Wait()
	if l.Calls() != 1 {
		t.Errorf("initialisation ran %d times, want 1", l.Calls())
	}
}

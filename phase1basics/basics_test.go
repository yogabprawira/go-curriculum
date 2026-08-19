package phase1basics

import (
	"strings"
	"testing"
)

func TestSum(t *testing.T) {
	if got := Sum(2, 3); got != 5 {
		t.Errorf("Sum(2,3) = %d, want 5", got)
	}
	if got := Sum(-1, 1); got != 0 {
		t.Errorf("Sum(-1,1) = %d, want 0", got)
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(7, 2)
	if err != nil {
		t.Fatalf("Divide(7,2) returned error: %v", err)
	}
	if got != 3 {
		t.Errorf("Divide(7,2) = %d, want 3 (integer division truncates)", got)
	}

	_, err = Divide(1, 0)
	if err == nil {
		t.Fatal("Divide(1,0) must return an error")
	}
	if !strings.Contains(err.Error(), "divide by zero") {
		t.Errorf("error = %q, want it to mention \"divide by zero\"", err)
	}
}

func TestFizzBuzz(t *testing.T) {
	cases := map[int]string{1: "1", 3: "Fizz", 5: "Buzz", 15: "FizzBuzz", 30: "FizzBuzz", 7: "7"}
	for in, want := range cases {
		if got := FizzBuzz(in); got != want {
			t.Errorf("FizzBuzz(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestFib(t *testing.T) {
	want := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}
	for i, w := range want {
		if got := Fib(i); got != w {
			t.Errorf("Fib(%d) = %d, want %d", i, got, w)
		}
	}
	if got := Fib(-3); got != 0 {
		t.Errorf("Fib(-3) = %d, want 0", got)
	}
	if got := Fib(50); got != 12586269025 {
		t.Errorf("Fib(50) = %d, want 12586269025", got)
	}
}

func TestMinMax(t *testing.T) {
	lo, hi, ok := MinMax([]int{3, -1, 7, 7, 0})
	if !ok || lo != -1 || hi != 7 {
		t.Errorf("MinMax = (%d,%d,%v), want (-1,7,true)", lo, hi, ok)
	}
	lo, hi, ok = MinMax(nil)
	if ok || lo != 0 || hi != 0 {
		t.Errorf("MinMax(nil) = (%d,%d,%v), want (0,0,false)", lo, hi, ok)
	}
	lo, hi, ok = MinMax([]int{42})
	if !ok || lo != 42 || hi != 42 {
		t.Errorf("MinMax([42]) = (%d,%d,%v), want (42,42,true)", lo, hi, ok)
	}
}

func TestCounter(t *testing.T) {
	c := Counter()
	for want := 1; want <= 3; want++ {
		if got := c(); got != want {
			t.Fatalf("call %d returned %d", want, got)
		}
	}
	other := Counter()
	if got := other(); got != 1 {
		t.Errorf("a second Counter must start over; got %d, want 1", got)
	}
}

func TestDeferOrder(t *testing.T) {
	got := DeferOrder()
	want := []string{"third", "second", "first"}
	if len(got) != len(want) {
		t.Fatalf("DeferOrder() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("DeferOrder() = %v, want %v (defers run LIFO)", got, want)
		}
	}
}

func TestSafeDivide(t *testing.T) {
	got, err := SafeDivide(10, 5)
	if err != nil || got != 2 {
		t.Errorf("SafeDivide(10,5) = (%d,%v), want (2,nil)", got, err)
	}
	_, err = SafeDivide(10, 0)
	if err == nil {
		t.Fatal("SafeDivide(10,0) must turn the panic into an error")
	}
	if !strings.Contains(err.Error(), "recovered") {
		t.Errorf("error = %q, want it to mention \"recovered\"", err)
	}
}

func TestReverse(t *testing.T) {
	cases := map[string]string{"": "", "a": "a", "hello": "olleh", "héllo": "olléh", "日本語": "語本日"}
	for in, want := range cases {
		if got := Reverse(in); got != want {
			t.Errorf("Reverse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWrapAdd(t *testing.T) {
	if got := WrapAdd(127, 1); got != -128 {
		t.Errorf("WrapAdd(127,1) = %d, want -128 — Go wraps silently, it does not panic", got)
	}
	if got := WrapAdd(-128, -1); got != 127 {
		t.Errorf("WrapAdd(-128,-1) = %d, want 127", got)
	}
}

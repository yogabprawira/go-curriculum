// Package phase1basics — Phase 1 solutions.
package phase1basics

import (
	"errors"
	"fmt"
	"strconv"
)

func Sum(a, b int) int { return a + b }

// The error is constructed with fmt.Errorf so the operands appear in the message.
// A caller that only wants to detect the case should compare against a sentinel
// (phase 4) — this one only has to be readable.
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("divide by zero: %d/%d", a, b)
	}
	return a / b, nil
}

// Test 15 first: 3 and 5 both match it, so their branches would swallow it.
func FizzBuzz(n int) string {
	switch {
	case n%15 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return strconv.Itoa(n)
	}
}

// Two rolling variables, no allocation, O(n). The recursive version is O(2^n)
// and Go will not optimise it away.
func Fib(n int) int {
	if n <= 0 {
		return 0
	}
	a, b := 0, 1
	for i := 1; i < n; i++ {
		a, b = b, a+b
	}
	return b
}

// Named results make the empty case obvious: the bare `return` sends back
// (0, 0, false) without repeating the zero values.
func MinMax(xs []int) (min, max int, ok bool) {
	if len(xs) == 0 {
		return
	}
	min, max, ok = xs[0], xs[0], true
	for _, x := range xs[1:] {
		if x < min {
			min = x
		}
		if x > max {
			max = x
		}
	}
	return
}

// n is captured by reference: the closure and the variable share storage, so it
// survives after Counter returns. Each call to Counter allocates a fresh n.
func Counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

// The result must be named. With `return out` the return value is assigned
// first and the defers then mutate a variable nobody reads; with a named result
// the defers append to the value that is actually returned.
func DeferOrder() (out []string) {
	defer func() { out = append(out, "first") }()
	defer func() { out = append(out, "second") }()
	defer func() { out = append(out, "third") }()
	return
}

// recover only works inside a deferred function, and only unwinds the panicking
// goroutine. Assigning to the named `err` is how the recovered value escapes.
func SafeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("recovered from panic: " + fmt.Sprint(r))
		}
	}()
	return a / b, nil
}

// []rune(s) decodes UTF-8 into code points; reversing bytes would split the
// multi-byte sequences and produce mojibake. (Combining marks would still need
// grapheme-cluster handling — that is what golang.org/x/text is for.)
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// No overflow check exists in Go: signed overflow is defined as two's-complement
// wrapping, in every build mode. If you need detection, check before you add.
func WrapAdd(a, b int8) int8 { return a + b }

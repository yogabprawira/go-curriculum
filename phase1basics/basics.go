// Package phase1basics — Phase 1: types, functions, control flow, defer/recover.
//
// Read first: A Tour of Go (Basics + Flow control) and Effective Go "Semicolons"
// through "Functions".
//
// Go has no `todo!()`, so every stub panics. An unimplemented function compiles
// and fails loudly at run time — that is your starting line.
//
// Run this phase:  go test ./phase1basics
// Run one test:    go test ./phase1basics -run TestFib
package phase1basics

// Sum adds two ints. The warm-up: prove your toolchain works.
func Sum(a, b int) int {
	panic("TODO: implement Sum")
}

// Divide returns a/b, or an error when b == 0.
// Go has no exceptions for this: errors are values you return and callers check.
// Use errors.New or fmt.Errorf. The error string must contain "divide by zero".
func Divide(a, b int) (int, error) {
	panic("TODO: implement Divide")
}

// FizzBuzz classifies one number: "FizzBuzz" for multiples of 15, "Fizz" for 3,
// "Buzz" for 5, otherwise the decimal digits (use strconv.Itoa, not fmt.Sprint —
// know the difference in cost).
func FizzBuzz(n int) string {
	panic("TODO: implement FizzBuzz")
}

// Fib returns the nth Fibonacci number, iteratively. Fib(0)=0, Fib(1)=1.
// Negative n returns 0. Do not recurse: Go has no tail-call optimisation.
func Fib(n int) int {
	panic("TODO: implement Fib")
}

// MinMax returns the smallest and largest element of xs.
// ok is false (and min/max are zero) for an empty slice.
// Named results document the return order — use them.
func MinMax(xs []int) (min, max int, ok bool) {
	panic("TODO: implement MinMax")
}

// Counter returns a function that yields 1, 2, 3, ... on successive calls.
// The counter variable lives in the closure, not in a package-level var.
// Two Counters must be independent of each other.
func Counter() func() int {
	panic("TODO: implement Counter")
}

// DeferOrder must append "first", "second", "third" using three separate
// `defer` statements, in that source order, then return the slice.
//
// Deferred calls run LIFO, so the returned slice is ["third","second","first"].
// You will need a named result — a plain `return out` copies the slice header
// before the defers run.
func DeferOrder() (out []string) {
	panic("TODO: implement DeferOrder")
}

// SafeDivide returns a/b, but converts the runtime panic from b == 0 into an
// error using defer + recover. The returned error message must contain "recovered".
//
// This is the ONLY place in this curriculum where recover is the right answer:
// crossing a package boundary you do not control. Do not use panic/recover for
// ordinary control flow.
func SafeDivide(a, b int) (result int, err error) {
	panic("TODO: implement SafeDivide")
}

// Reverse reverses a string by runes, not bytes.
// "héllo" must survive; a byte-wise reverse would corrupt the multi-byte é.
func Reverse(s string) string {
	panic("TODO: implement Reverse")
}

// WrapAdd adds two int8 values. Unlike Rust, Go integer overflow is defined and
// silent: it wraps two's complement in every build mode. 127+1 == -128.
// Implement it as a plain a+b and let the test prove the semantics to you.
func WrapAdd(a, b int8) int8 {
	panic("TODO: implement WrapAdd")
}

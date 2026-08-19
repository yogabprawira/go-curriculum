// Package phase7generics — Phase 7: generics, io interfaces, encoding/json.
//
// Read first: the "Tutorial: Getting started with generics" and the type
// parameters proposal's constraint section; then the io and encoding/json docs.
//
// Generics arrived in Go 1.18 and the community rule has settled: reach for
// them for containers and for functions over slices/maps, not to avoid writing
// two concrete functions. If an interface with a method expresses it, use that.
//
// Run this phase: go test ./phase7generics
package phase7generics

import (
	"cmp"
	"io"
	"iter"
)

// Map applies f to every element, returning a new slice. Two type parameters:
// the input element type and the output element type.
func Map[T, U any](xs []T, f func(T) U) []U {
	panic("TODO: implement Map")
}

// Filter keeps the elements for which keep is true.
func Filter[T any](xs []T, keep func(T) bool) []T {
	panic("TODO: implement Filter")
}

// Reduce folds xs into a single value, left to right.
func Reduce[T, U any](xs []T, init U, f func(U, T) U) U {
	panic("TODO: implement Reduce")
}

// Number constrains to the numeric types, and the ~ means "any type whose
// underlying type is this" — so `type Celsius float64` satisfies it too.
type Number interface {
	~int | ~int64 | ~float64
}

// Sum adds every element. The zero value of T is spelled `var zero T`.
func Sum[T Number](xs []T) T {
	panic("TODO: implement Sum")
}

// Keys returns the map's keys in unspecified order. K must be comparable —
// that is the constraint map keys already require.
func Keys[K comparable, V any](m map[K]V) []K {
	panic("TODO: implement Keys")
}

// MaxOf returns the largest element; ok is false for an empty slice.
// cmp.Ordered is the stdlib constraint for < and >.
func MaxOf[T cmp.Ordered](xs []T) (max T, ok bool) {
	panic("TODO: implement MaxOf")
}

// GroupBy buckets xs by the key that key(x) returns, preserving input order
// inside each bucket.
func GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T {
	panic("TODO: implement GroupBy")
}

// Ptr returns a pointer to v. Trivial, and the most-copied generic helper in Go:
// it lets you write `Ptr(42)` where an *int is wanted, because you cannot take
// the address of a literal.
func Ptr[T any](v T) *T {
	panic("TODO: implement Ptr")
}

// Stack is a generic LIFO stack. Its zero value is an empty stack.
type Stack[T any] struct {
	items []T
}

// Push appends v.
func (s *Stack[T]) Push(v T) {
	panic("TODO: implement Stack.Push")
}

// Pop removes the top element; ok is false when empty.
// Zero the vacated slot: with T = *Thing, leaving it set keeps the object alive.
func (s *Stack[T]) Pop() (v T, ok bool) {
	panic("TODO: implement Stack.Pop")
}

// Len reports the number of items.
func (s *Stack[T]) Len() int {
	panic("TODO: implement Stack.Len")
}

// All returns a range-over-func iterator (Go 1.23+) over index/value pairs.
// The body you return must call yield for each element and stop as soon as
// yield returns false — that is how `break` in the caller's loop reaches you.
func All[T any](xs []T) iter.Seq2[int, T] {
	panic("TODO: implement All")
}

// CountLines counts the lines in r. A final line with no trailing newline still
// counts. Use bufio.Scanner and check scanner.Err() — ignoring it hides read
// failures as "the file just ended".
func CountLines(r io.Reader) (int, error) {
	panic("TODO: implement CountLines")
}

// UpperWriter wraps an io.Writer and upper-cases ASCII letters on the way through.
// This is the decorator pattern that makes io composable — gzip, bufio, and
// cipher.StreamWriter are all this shape.
type UpperWriter struct {
	W io.Writer
}

// Write upper-cases p and writes it to W.
//
// The io.Writer contract: the returned n counts bytes CONSUMED from p, and
// n < len(p) must come with a non-nil error. Do not mutate p — the caller owns it.
func (u UpperWriter) Write(p []byte) (int, error) {
	panic("TODO: implement UpperWriter.Write")
}

// Config is decoded from JSON. Struct tags map field names; `omitempty` drops
// zero values on encode. Fields must be exported or encoding/json cannot see them.
type Config struct {
	Name  string `json:"name"`
	Port  int    `json:"port"`
	Debug bool   `json:"debug,omitempty"`
}

// LoadConfig decodes data into a Config whose defaults are Port 8080 and
// Name "app". Unmarshal only overwrites the keys that are present — so set the
// defaults first and decode on top. Malformed JSON must return an error.
func LoadConfig(data []byte) (Config, error) {
	panic("TODO: implement LoadConfig")
}

// DumpConfig encodes c as JSON.
func DumpConfig(c Config) ([]byte, error) {
	panic("TODO: implement DumpConfig")
}

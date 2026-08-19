// Package phase7generics — Phase 7 solutions.
package phase7generics

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"io"
	"iter"
)

// U cannot be inferred from xs alone, but it is inferred from f's return type,
// so callers write Map(xs, f) and never Map[int, string](xs, f).
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

func Filter[T any](xs []T, keep func(T) bool) []T {
	out := make([]T, 0, len(xs))
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func Reduce[T, U any](xs []T, init U, f func(U, T) U) U {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

type Number interface {
	~int | ~int64 | ~float64
}

// `var total T` is how you write "the zero value of a type parameter" — you
// cannot write 0, because T might not be numeric in a looser constraint.
func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// V is declared but unused in the body: that is fine and necessary — it is what
// makes this callable with any map value type.
func Keys[K comparable, V any](m map[K]V) []K {
	out := make([]K, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// cmp.Ordered covers every type that supports <. The two-value return avoids
// inventing a "minimum possible T", which is impossible generically.
func MaxOf[T cmp.Ordered](xs []T) (max T, ok bool) {
	if len(xs) == 0 {
		return max, false
	}
	max = xs[0]
	for _, x := range xs[1:] {
		if x > max {
			max = x
		}
	}
	return max, true
}

// append to a missing map key works: the zero value of []T is nil, and
// append(nil, x) allocates. No "if the bucket doesn't exist" branch needed.
func GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T {
	out := make(map[K][]T)
	for _, x := range xs {
		k := key(x)
		out[k] = append(out[k], x)
	}
	return out
}

// v is a parameter, so it is addressable — which is exactly the trick, since
// &42 is not legal Go.
func Ptr[T any](v T) *T { return &v }

type Stack[T any] struct {
	items []T
}

// Methods cannot add their own type parameters; they use the receiver's.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// `var zero T` supplies the empty-case return. Zeroing the vacated slot matters
// when T is a pointer or contains one: the array still references it otherwise,
// and the GC cannot collect it.
func (s *Stack[T]) Pop() (v T, ok bool) {
	n := len(s.items) - 1
	if n < 0 {
		var zero T
		return zero, false
	}
	v = s.items[n]
	var zero T
	s.items[n] = zero
	s.items = s.items[:n]
	return v, true
}

func (s *Stack[T]) Len() int { return len(s.items) }

// A range-over-func iterator is just a function taking yield. Returning early
// when yield reports false is what makes `break` in the caller work — omit it
// and the loop body keeps running after the break.
func All[T any](xs []T) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i, x := range xs {
			if !yield(i, x) {
				return
			}
		}
	}
}

// Scanner's default split is ScanLines, which strips \r\n too. It caps lines at
// 64 KiB; for longer lines call scanner.Buffer, or use bufio.Reader.ReadString.
// The Err() check is mandatory: Scan() returning false means "done OR broken".
func CountLines(r io.Reader) (int, error) {
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
	}
	return n, sc.Err()
}

type UpperWriter struct {
	W io.Writer
}

// bytes.ToUpper allocates a new slice, so p is untouched — the io.Writer
// contract forbids retaining or modifying p. The returned n is len(p), the
// bytes consumed, even though the bytes written downstream are different ones.
func (u UpperWriter) Write(p []byte) (int, error) {
	if _, err := u.W.Write(bytes.ToUpper(p)); err != nil {
		return 0, err
	}
	return len(p), nil
}

type Config struct {
	Name  string `json:"name"`
	Port  int    `json:"port"`
	Debug bool   `json:"debug,omitempty"`
}

// Defaults first, then decode on top: Unmarshal writes only the fields the JSON
// actually contains, so absent keys keep their pre-set values. Unknown fields
// are silently ignored — use json.Decoder with DisallowUnknownFields to catch
// typos in config files.
func LoadConfig(data []byte) (Config, error) {
	c := Config{Name: "app", Port: 8080}
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, err
	}
	return c, nil
}

func DumpConfig(c Config) ([]byte, error) { return json.Marshal(c) }

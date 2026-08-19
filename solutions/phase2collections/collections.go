// Package phase2collections — Phase 2 solutions.
package phase2collections

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// slices.Clone is the stdlib answer and preserves nil. By hand it is
// `if xs == nil { return nil }; out := make([]int, len(xs)); copy(out, xs)`.
func Clone(xs []int) []int { return slices.Clone(xs) }

// No return value needed: xs is a header pointing at the caller's array.
// Length changes (append) would NOT be visible — only element writes are.
func MutateFirst(xs []int) {
	if len(xs) > 0 {
		xs[0] = 99
	}
}

// Allocate exactly len(a)+len(b) so the result owns its memory. The classic bug
// is `append(a, b...)`: when cap(a) > len(a) it writes b into a's spare capacity,
// silently corrupting anything else viewing that array.
func Concat(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	out = append(out, a...)
	out = append(out, b...)
	return out
}

// append(xs[:i], xs[i+1:]...) shifts the tail down in place — O(n) copy, no
// allocation. For slices of pointers, zero the freed tail slot too or you leak.
func RemoveAt(xs []int, i int) []int {
	if i < 0 || i >= len(xs) {
		return xs
	}
	return append(xs[:i], xs[i+1:]...)
}

// Pre-sizing capacity to len(xs) trades a little memory for zero regrowth.
func Filter(xs []int, keep func(int) bool) []int {
	out := make([]int, 0, len(xs))
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// A set as map[int]struct{}: struct{} occupies zero bytes, unlike bool.
func Dedup(xs []int) []int {
	seen := make(map[int]struct{}, len(xs))
	out := make([]int, 0, len(xs))
	for _, x := range xs {
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
	}
	return out
}

// The chunks are sub-slices sharing xs's array — cheap, but a write through one
// chunk is visible in xs. Clone each chunk if the caller must own them.
func Chunk(xs []int, size int) [][]int {
	if size <= 0 {
		return nil
	}
	var out [][]int
	for i := 0; i < len(xs); i += size {
		out = append(out, xs[i:min(i+size, len(xs))])
	}
	return out
}

// One make per row. `make([][]int, rows)` alone leaves every row nil, and one
// shared backing array (the "flat array" optimisation) is a different type of
// bug unless you slice it deliberately per row.
func Matrix(rows, cols int) [][]int {
	m := make([][]int, rows)
	for i := range m {
		m[i] = make([]int, cols)
	}
	return m
}

// A nil map reads fine (zero value) but panics on write, so make it first.
// strings.Fields splits on any run of whitespace and drops empties.
func WordCount(s string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(s) {
		counts[strings.ToLower(w)]++
	}
	return counts
}

// slices.Sorted(maps.Keys(m)) is the one-liner in modern Go; spelled out here so
// the two steps — collect, then sort — stay visible.
func SortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Iterating a map yields keys in random order, so "last write wins" would make
// this function non-deterministic. Keeping the smallest key removes the coin flip.
func Invert(m map[string]int) map[int]string {
	out := make(map[int]string, len(m))
	for k, v := range m {
		if prev, ok := out[v]; !ok || k < prev {
			out[v] = k
		}
	}
	return out
}

func Sizes(s string) (bytes, runes int) {
	return len(s), utf8.RuneCountInString(s)
}

// Builder writes into one growing []byte and hands it to the string without a
// final copy. Grow() pre-sizes it so there is at most one allocation.
func Join(xs []string, sep string) string {
	if len(xs) == 0 {
		return ""
	}
	var b strings.Builder
	n := len(sep) * (len(xs) - 1)
	for _, x := range xs {
		n += len(x)
	}
	b.Grow(n)
	b.WriteString(xs[0])
	for _, x := range xs[1:] {
		b.WriteString(sep)
		b.WriteString(x)
	}
	return b.String()
}

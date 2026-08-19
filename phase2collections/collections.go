// Package phase2collections — Phase 2: slices, maps, strings, runes.
//
// Read first: "Go Slices: usage and internals" and "Strings, bytes, runes and
// characters in Go" on the Go blog.
//
// This is Go's version of Rust's ownership chapter: nothing stops you here, so
// the mistakes are silent. A slice is a view (ptr, len, cap) over an array —
// copying the slice copies the view, not the data. Half the production bugs in
// this language are one of: an unintended shared backing array, a nil map write,
// or a range variable used after the loop.
//
// Run this phase: go test ./phase2collections
package phase2collections

// Clone returns a copy of xs that shares no memory with it.
// nil in, nil out. Use the builtin `slices` package or make+copy — not append
// to a nil slice, and think about why append is the wrong tool here.
func Clone(xs []int) []int {
	panic("TODO: implement Clone")
}

// MutateFirst sets xs[0] to 99 (no-op on an empty slice).
// Nothing is returned: the caller sees the change, because the slice header the
// caller passed points at the same backing array. Prove it to yourself.
func MutateFirst(xs []int) {
	panic("TODO: implement MutateFirst")
}

// Concat returns a+b as a new slice that aliases neither input.
// `append(a, b...)` is a trap: if a has spare capacity it writes into a's array.
func Concat(a, b []int) []int {
	panic("TODO: implement Concat")
}

// RemoveAt removes the element at index i, preserving order.
// An out-of-range i returns xs unchanged. The result may reuse xs's array.
func RemoveAt(xs []int, i int) []int {
	panic("TODO: implement RemoveAt")
}

// Filter returns the elements for which keep reports true, in order.
func Filter(xs []int, keep func(int) bool) []int {
	panic("TODO: implement Filter")
}

// Dedup removes duplicates, keeping the first occurrence of each value.
func Dedup(xs []int) []int {
	panic("TODO: implement Dedup")
}

// Chunk splits xs into consecutive groups of at most size elements.
// size <= 0 returns nil. The final chunk may be short.
func Chunk(xs []int, size int) [][]int {
	panic("TODO: implement Chunk")
}

// Matrix allocates a rows x cols grid of zeroes.
// Each row must be independent: writing m[0][0] must not change m[1][0].
func Matrix(rows, cols int) [][]int {
	panic("TODO: implement Matrix")
}

// WordCount counts whitespace-separated words, case-insensitively.
// "The the THE" -> {"the": 3}. Watch for the nil-map write panic.
func WordCount(s string) map[string]int {
	panic("TODO: implement WordCount")
}

// SortedKeys returns m's keys in ascending order.
// Map iteration order in Go is deliberately randomised — never depend on it.
func SortedKeys(m map[string]int) []string {
	panic("TODO: implement SortedKeys")
}

// Invert swaps keys and values. On duplicate values, the smallest key wins,
// so the result is deterministic despite random map iteration order.
func Invert(m map[string]int) map[int]string {
	panic("TODO: implement Invert")
}

// Sizes returns the byte length and the rune (code point) count of s.
// len(s) is bytes. Counting runes needs utf8.RuneCountInString or a range loop.
func Sizes(s string) (bytes, runes int) {
	panic("TODO: implement Sizes")
}

// Join concatenates xs separated by sep, WITHOUT calling strings.Join.
// Use strings.Builder: `out += x` in a loop is O(n^2) because strings are
// immutable, so every += allocates a whole new string.
func Join(xs []string, sep string) string {
	panic("TODO: implement Join")
}

package phase8advanced

import (
	"reflect"
	"strings"
	"testing"
)

// Benchmarks are not exercises — they are already written. Run them:
//
//	go test ./phase8advanced -bench . -benchmem
//
// Read the columns: ns/op is time, B/op is bytes allocated, allocs/op is the
// number of allocations. The last one is usually the number you can act on.
//
// b.Loop() (Go 1.24+) replaces `for i := 0; i < b.N; i++` and keeps the compiler
// from optimising the body away.

func BenchmarkConcatPlus(b *testing.B) {
	parts := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	for b.Loop() {
		s := ""
		for _, p := range parts {
			s += p // O(n^2): every += allocates a new string
		}
		_ = s
	}
}

func BenchmarkConcatBuilder(b *testing.B) {
	parts := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	for b.Loop() {
		var sb strings.Builder
		for _, p := range parts {
			sb.WriteString(p)
		}
		_ = sb.String()
	}
}

func BenchmarkAppendNoPrealloc(b *testing.B) {
	for b.Loop() {
		var xs []int
		for i := range 1000 {
			xs = append(xs, i) // ~10 reallocations and copies
		}
		_ = xs
	}
}

func BenchmarkAppendPrealloc(b *testing.B) {
	for b.Loop() {
		xs := make([]int, 0, 1000)
		for i := range 1000 {
			xs = append(xs, i) // exactly one allocation
		}
		_ = xs
	}
}

// FuzzKVRoundTrip is a property test: whatever FormatKV writes, ParseKV must
// read back unchanged. Seeds run during a plain `go test`; to actually fuzz:
//
//	go test ./phase8advanced -fuzz FuzzKVRoundTrip -fuzztime 30s
//
// A crash is written to testdata/fuzz/ and replays forever after as a unit test.
func FuzzKVRoundTrip(f *testing.F) {
	f.Add("a", "1")
	f.Add("key", "a=b")
	f.Add("x", "")
	f.Fuzz(func(t *testing.T, k, v string) {
		// The format has no escaping, so restrict the input to what it can encode.
		if k == "" || strings.ContainsAny(k, "=,") || strings.Contains(v, ",") {
			t.Skip()
		}
		in := map[string]string{k: v}
		out, err := ParseKV(FormatKV(in))
		if err != nil {
			t.Fatalf("round trip failed: %v", err)
		}
		if !reflect.DeepEqual(in, out) {
			t.Fatalf("round trip changed the data: %v -> %v", in, out)
		}
	})
}

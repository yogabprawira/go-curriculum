package phase8advanced

import (
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type sample struct {
	Name   string `json:"name" db:"user_name"`
	Age    int    `json:"age"`
	hidden bool
}

func TestFieldNames(t *testing.T) {
	want := []string{"Name", "Age"}
	if got := FieldNames(sample{}); !reflect.DeepEqual(got, want) {
		t.Errorf("FieldNames(value) = %v, want %v (unexported fields are skipped)", got, want)
	}
	if got := FieldNames(&sample{}); !reflect.DeepEqual(got, want) {
		t.Errorf("FieldNames(pointer) = %v, want %v", got, want)
	}
	if got := FieldNames(42); got != nil {
		t.Errorf("FieldNames(42) = %v, want nil", got)
	}
}

func TestTagOf(t *testing.T) {
	if got := TagOf(sample{}, "Name", "json"); got != "name" {
		t.Errorf("TagOf(json) = %q, want \"name\"", got)
	}
	if got := TagOf(sample{}, "Name", "db"); got != "user_name" {
		t.Errorf("TagOf(db) = %q, want \"user_name\"", got)
	}
	if got := TagOf(sample{}, "Age", "db"); got != "" {
		t.Errorf("TagOf(missing key) = %q, want \"\"", got)
	}
	if got := TagOf(sample{}, "Nope", "json"); got != "" {
		t.Errorf("TagOf(missing field) = %q, want \"\"", got)
	}
}

func TestIsNilValue(t *testing.T) {
	var p *sample
	var m map[string]int
	var fn func()
	cases := []struct {
		in   any
		want bool
	}{
		{nil, true},
		{p, true}, // the typed nil: p != nil as an `any`, but the value is nil
		{m, true},
		{fn, true},
		{[]int(nil), true},
		{&sample{}, false},
		{42, false},
		{"", false},
	}
	for _, c := range cases {
		if got := IsNilValue(c.in); got != c.want {
			t.Errorf("IsNilValue(%#v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMemoize(t *testing.T) {
	var mu sync.Mutex
	calls := map[int]int{}
	slow := func(n int) int {
		mu.Lock()
		calls[n]++
		mu.Unlock()
		return n * n
	}
	fast := Memoize(slow)

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got := fast(9); got != 81 {
				t.Errorf("fast(9) = %d, want 81", got)
			}
		}()
	}
	wg.Wait()
	if fast(3) != 9 || fast(3) != 9 {
		t.Fatal("fast(3) should be 9")
	}
	mu.Lock()
	defer mu.Unlock()
	if calls[3] != 1 {
		t.Errorf("underlying f called %d times for 3, want 1", calls[3])
	}
	if calls[9] > 1 {
		t.Errorf("underlying f called %d times for 9 under concurrency, want 1", calls[9])
	}
}

func TestSafeGo(t *testing.T) {
	if err := SafeGo(func() {}); err != nil {
		t.Errorf("SafeGo(noop) = %v, want nil", err)
	}
	err := SafeGo(func() { panic("boom") })
	if err == nil {
		t.Fatal("SafeGo must convert the panic into an error")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("err = %q, want it to mention \"boom\"", err)
	}
}

func TestBufPool(t *testing.T) {
	var p BufPool // zero value must work
	b := p.Get()
	if b == nil {
		t.Fatal("Get returned nil")
	}
	b.WriteString("dirty")
	p.Put(b)

	b2 := p.Get()
	if b2.Len() != 0 {
		t.Errorf("pooled buffer still holds %q; Get must Reset it", b2.String())
	}
}

func TestStructAlignment(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Skip("sizes below assume a 64-bit platform")
	}
	if got := PaddedSize(); got != 24 {
		t.Errorf("PaddedSize = %d, want 24 (bool, int64, bool pads to 8+8+8)", got)
	}
	if got := PackedSize(); got != 16 {
		t.Errorf("PackedSize = %d, want 16 (int64, bool, bool packs to 8+1+1+padding)", got)
	}
}

func TestParseFormatKV(t *testing.T) {
	got, err := ParseKV("a=1,b=2")
	if err != nil {
		t.Fatalf("ParseKV errored: %v", err)
	}
	if !reflect.DeepEqual(got, map[string]string{"a": "1", "b": "2"}) {
		t.Errorf("ParseKV = %v", got)
	}
	if got, err := ParseKV(""); err != nil || len(got) != 0 {
		t.Errorf("ParseKV(\"\") = (%v,%v), want (empty,nil)", got, err)
	}
	if got, err := ParseKV("k=a=b"); err != nil || got["k"] != "a=b" {
		t.Errorf("ParseKV(\"k=a=b\") = (%v,%v), want k -> \"a=b\"", got, err)
	}
	_, err = ParseKV("oops")
	if err == nil || !strings.Contains(err.Error(), "missing '='") {
		t.Errorf("ParseKV(\"oops\") error = %v, want it to mention missing '='", err)
	}
	if got := FormatKV(map[string]string{"b": "2", "a": "1"}); got != "a=1,b=2" {
		t.Errorf("FormatKV = %q, want \"a=1,b=2\" (sorted for determinism)", got)
	}
	if got := FormatKV(nil); got != "" {
		t.Errorf("FormatKV(nil) = %q, want \"\"", got)
	}
}

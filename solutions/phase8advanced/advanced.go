// Package phase8advanced — Phase 8 solutions.
package phase8advanced

import (
	"bytes"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"unsafe"
)

// reflect.TypeOf gives the static type; Elem() steps through the pointer.
// PkgPath is non-empty exactly for unexported fields — reflect can see them but
// refuses to read them, which is why encoding/json ignores them too.
func FieldNames(v any) []string {
	t := reflect.TypeOf(v)
	if t == nil {
		return nil
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	var names []string
	for i := range t.NumField() {
		f := t.Field(i)
		if f.PkgPath != "" { // unexported
			continue
		}
		names = append(names, f.Name)
	}
	return names
}

// Tag.Get returns "" for a missing key; Tag.Lookup distinguishes "absent" from
// "present but empty" when you need that.
func TagOf(v any, field, key string) string {
	t := reflect.TypeOf(v)
	if t == nil {
		return ""
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return ""
	}
	f, ok := t.FieldByName(field)
	if !ok {
		return ""
	}
	return f.Tag.Get(key)
}

// The Kind switch is mandatory: IsNil panics on an int. This is exactly what
// makes the typed-nil bug hard to defend against generically — and why the real
// fix is to never put a typed nil in an error/interface in the first place.
func IsNilValue(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface,
		reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return rv.IsNil()
	default:
		return false
	}
}

// One lock around check-compute-store. Note the cost: two concurrent calls for
// the SAME uncached key both compute, and a call for key A blocks a call for
// key B. Fixing both is what singleflight is for — this version is honest about
// its ceiling instead of pretending.
func Memoize(f func(int) int) func(int) int {
	var mu sync.Mutex
	cache := map[int]int{}
	return func(n int) int {
		mu.Lock()
		defer mu.Unlock()
		if v, ok := cache[n]; ok {
			return v
		}
		v := f(n)
		cache[n] = v
		return v
	}
}

// The recover must be inside the goroutine that panics — a recover in SafeGo's
// own frame would never fire. The channel is buffered so the goroutine can send
// and exit even if nobody is receiving yet.
func SafeGo(f func()) error {
	done := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("panic: %v", r)
			}
		}()
		f()
		done <- nil
	}()
	return <-done
}

type BufPool struct {
	pool sync.Pool
}

// sync.Pool.Get returns nil when the pool is empty and New is unset, so handle
// that instead of requiring a constructor — the zero value stays usable.
// Reset here rather than in Put so a caller who forgets Put costs nothing.
func (p *BufPool) Get() *bytes.Buffer {
	if v := p.pool.Get(); v != nil {
		b := v.(*bytes.Buffer)
		b.Reset()
		return b
	}
	return new(bytes.Buffer)
}

// A pool entry may be dropped at any GC, so never rely on getting yours back.
// In production, skip Put for buffers that grew past some cap, or the pool pins
// that memory for the life of the process.
func (p *BufPool) Put(b *bytes.Buffer) {
	if b == nil {
		return
	}
	p.pool.Put(b)
}

type Padded struct {
	A bool
	B int64
	C bool
}

type Packed struct {
	B    int64
	A, C bool
}

// Padded: bool(1) + 7 pad + int64(8) + bool(1) + 7 trailing pad = 24.
// Packed: int64(8) + bool + bool + 6 trailing pad = 16.
// The trailing padding exists so that []Padded elements stay 8-byte aligned.
// Check any struct with: go build -gcflags='-m' or `go vet -structtag`-adjacent
// tools such as fieldalignment from golang.org/x/tools.
func PaddedSize() uintptr { return unsafe.Sizeof(Padded{}) }
func PackedSize() uintptr { return unsafe.Sizeof(Packed{}) }

// strings.Cut is the right tool for "split on the first separator": it returns
// (before, after, found) and beats SplitN for readability.
func ParseKV(s string) (map[string]string, error) {
	out := make(map[string]string)
	if s == "" {
		return out, nil
	}
	for _, pair := range strings.Split(s, ",") {
		k, v, ok := strings.Cut(pair, "=")
		if !ok {
			return nil, fmt.Errorf("parse %q: missing '='", pair)
		}
		out[k] = v
	}
	return out, nil
}

// Sorted keys, because map iteration order is randomised and an unstable
// serialisation breaks caching, diffing, and every golden-file test.
func FormatKV(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(m[k])
	}
	return b.String()
}

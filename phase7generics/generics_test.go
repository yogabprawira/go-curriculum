package phase7generics

import (
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"
)

type Celsius float64 // named type: proves the ~ in the Number constraint

func TestMapFilterReduce(t *testing.T) {
	xs := []int{1, 2, 3, 4}
	if got := Map(xs, func(n int) string { return strings.Repeat("*", n) }); !reflect.DeepEqual(got, []string{"*", "**", "***", "****"}) {
		t.Errorf("Map = %v", got)
	}
	if got := Filter(xs, func(n int) bool { return n%2 == 1 }); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Errorf("Filter = %v, want [1 3]", got)
	}
	if got := Reduce(xs, 0, func(acc, n int) int { return acc + n }); got != 10 {
		t.Errorf("Reduce sum = %d, want 10", got)
	}
	if got := Reduce([]string{"a", "b"}, "", func(acc, s string) string { return acc + s }); got != "ab" {
		t.Errorf("Reduce concat = %q, want \"ab\"", got)
	}
}

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3}); got != 6 {
		t.Errorf("Sum ints = %d, want 6", got)
	}
	if got := Sum([]float64{1.5, 2.5}); got != 4 {
		t.Errorf("Sum floats = %v, want 4", got)
	}
	if got := Sum([]Celsius{1, 2}); got != 3 {
		t.Errorf("Sum Celsius = %v, want 3 — the ~ in the constraint allows named types", got)
	}
	if got := Sum([]int(nil)); got != 0 {
		t.Errorf("Sum(nil) = %d, want 0", got)
	}
}

func TestKeysAndMax(t *testing.T) {
	keys := Keys(map[string]int{"a": 1, "b": 2})
	if len(keys) != 2 {
		t.Fatalf("Keys = %v, want 2 keys", keys)
	}
	if got, ok := MaxOf([]int{3, 9, 4}); !ok || got != 9 {
		t.Errorf("MaxOf = (%d,%v), want (9,true)", got, ok)
	}
	if got, ok := MaxOf([]string{"pear", "apple"}); !ok || got != "pear" {
		t.Errorf("MaxOf strings = (%q,%v), want (\"pear\",true)", got, ok)
	}
	if _, ok := MaxOf([]int(nil)); ok {
		t.Error("MaxOf(nil) must report ok=false")
	}
}

func TestGroupBy(t *testing.T) {
	got := GroupBy([]string{"apple", "avocado", "fig", "beet"}, func(s string) byte { return s[0] })
	want := map[byte][]string{'a': {"apple", "avocado"}, 'f': {"fig"}, 'b': {"beet"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GroupBy = %v, want %v", got, want)
	}
}

func TestPtr(t *testing.T) {
	p := Ptr(42)
	if p == nil || *p != 42 {
		t.Fatalf("Ptr(42) = %v", p)
	}
	s := Ptr("hi")
	if *s != "hi" {
		t.Errorf("Ptr(\"hi\") = %q", *s)
	}
}

func TestStack(t *testing.T) {
	var s Stack[string]
	if _, ok := s.Pop(); ok {
		t.Error("Pop on an empty stack must report ok=false")
	}
	s.Push("a")
	s.Push("b")
	if s.Len() != 2 {
		t.Fatalf("Len = %d, want 2", s.Len())
	}
	if v, ok := s.Pop(); !ok || v != "b" {
		t.Errorf("Pop = (%q,%v), want (\"b\",true)", v, ok)
	}
}

func TestAll(t *testing.T) {
	var idx []int
	var vals []string
	for i, v := range All([]string{"x", "y", "z"}) {
		idx = append(idx, i)
		vals = append(vals, v)
	}
	if !reflect.DeepEqual(idx, []int{0, 1, 2}) || !reflect.DeepEqual(vals, []string{"x", "y", "z"}) {
		t.Errorf("All = %v %v", idx, vals)
	}

	count := 0
	for range All([]string{"x", "y", "z"}) {
		count++
		break // yield must return false here and your loop must stop
	}
	if count != 1 {
		t.Errorf("iterated %d times after break, want 1", count)
	}
}

func TestCountLines(t *testing.T) {
	cases := map[string]int{"": 0, "one\n": 1, "one\ntwo\n": 2, "one\ntwo": 2, "\n\n": 2}
	for in, want := range cases {
		got, err := CountLines(strings.NewReader(in))
		if err != nil {
			t.Fatalf("CountLines(%q) errored: %v", in, err)
		}
		if got != want {
			t.Errorf("CountLines(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestUpperWriter(t *testing.T) {
	var buf bytes.Buffer
	w := UpperWriter{W: &buf}
	src := []byte("hello, go")
	n, err := w.Write(src)
	if err != nil {
		t.Fatalf("Write errored: %v", err)
	}
	if n != len(src) {
		t.Errorf("n = %d, want %d (n counts bytes consumed from p)", n, len(src))
	}
	if buf.String() != "HELLO, GO" {
		t.Errorf("wrote %q, want \"HELLO, GO\"", buf.String())
	}
	if string(src) != "hello, go" {
		t.Error("Write mutated its argument; the caller owns p")
	}
	// It is an io.Writer, so it composes with the rest of the stdlib.
	var buf2 bytes.Buffer
	if _, err := io.WriteString(UpperWriter{W: &buf2}, "abc"); err != nil || buf2.String() != "ABC" {
		t.Errorf("io.WriteString through UpperWriter = %q, %v", buf2.String(), err)
	}
}

func TestConfigJSON(t *testing.T) {
	c, err := LoadConfig([]byte(`{"name":"svc"}`))
	if err != nil {
		t.Fatalf("LoadConfig errored: %v", err)
	}
	if c.Name != "svc" || c.Port != 8080 || c.Debug {
		t.Errorf("LoadConfig = %+v, want {svc 8080 false}", c)
	}
	c, err = LoadConfig([]byte(`{"port":9000,"debug":true}`))
	if err != nil {
		t.Fatalf("LoadConfig errored: %v", err)
	}
	if c.Name != "app" || c.Port != 9000 || !c.Debug {
		t.Errorf("LoadConfig = %+v, want {app 9000 true}", c)
	}
	if _, err := LoadConfig([]byte(`{oops`)); err == nil {
		t.Error("malformed JSON must return an error")
	}

	b, err := DumpConfig(Config{Name: "svc", Port: 80})
	if err != nil {
		t.Fatalf("DumpConfig errored: %v", err)
	}
	if got := string(b); got != `{"name":"svc","port":80}` {
		t.Errorf("DumpConfig = %s, want {\"name\":\"svc\",\"port\":80} — omitempty drops Debug", got)
	}
}

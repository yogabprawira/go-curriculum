package phase3structs

import (
	"math"
	"strings"
	"testing"
)

func TestPointValueSemantics(t *testing.T) {
	p := Point{1, 2}
	q := Point{3, 4}
	if got := p.Add(q); got != (Point{4, 6}) {
		t.Errorf("Add = %v, want (4, 6)", got)
	}
	if p != (Point{1, 2}) {
		t.Error("Add mutated its receiver; a value receiver must not")
	}
	if got := (Point{0, 0}).Dist(Point{3, 4}); math.Abs(got-5) > 1e-9 {
		t.Errorf("Dist = %v, want 5", got)
	}
	p.Scale(2)
	if p != (Point{2, 4}) {
		t.Errorf("after Scale(2), p = %v, want (2, 4)", p)
	}
	if got := (Point{1.5, -2}).String(); got != "(1.5, -2)" {
		t.Errorf("String = %q, want \"(1.5, -2)\"", got)
	}
}

func TestPointIsComparable(t *testing.T) {
	// Structs of comparable fields are comparable and usable as map keys.
	seen := map[Point]bool{{1, 2}: true}
	if !seen[Point{1, 2}] {
		t.Error("Point should work as a map key")
	}
}

func TestCounter(t *testing.T) {
	var c Counter // zero value must be usable
	if c.Value() != 0 {
		t.Fatalf("zero Counter has value %d, want 0", c.Value())
	}
	c.Inc()
	c.Inc()
	if c.Value() != 2 {
		t.Errorf("after two Inc, value = %d, want 2", c.Value())
	}
}

func TestIncAll(t *testing.T) {
	cs := make([]Counter, 3)
	IncAll(cs)
	for i, c := range cs {
		if c.Value() != 1 {
			t.Fatalf("cs[%d] = %d, want 1 — the range variable is a copy, index instead", i, c.Value())
		}
	}
}

func TestEmbedding(t *testing.T) {
	u := User{Base: Base{ID: 7}, Name: "Ada"}
	if u.ID != 7 {
		t.Error("embedded fields are promoted: u.ID should reach u.Base.ID")
	}
	if got := u.Base.Describe(); got != "base #7" {
		t.Errorf("Base.Describe = %q, want \"base #7\"", got)
	}
	if got := u.Describe(); got != "user Ada (base #7)" {
		t.Errorf("User.Describe = %q, want \"user Ada (base #7)\"", got)
	}
}

func TestNewUser(t *testing.T) {
	u, err := NewUser(1, "Grace")
	if err != nil {
		t.Fatalf("NewUser returned %v", err)
	}
	if u == nil || u.Name != "Grace" || u.ID != 1 {
		t.Fatalf("NewUser = %+v", u)
	}
	_, err = NewUser(2, "")
	if err == nil {
		t.Fatal("NewUser with an empty name must fail")
	}
	if !strings.Contains(err.Error(), "empty name") {
		t.Errorf("error = %q, want it to mention \"empty name\"", err)
	}
}

func TestIntStack(t *testing.T) {
	var s IntStack
	if _, ok := s.Pop(); ok {
		t.Error("Pop on an empty stack must report ok=false")
	}
	s.Push(1)
	s.Push(2)
	if s.Len() != 2 {
		t.Fatalf("Len = %d, want 2", s.Len())
	}
	if v, ok := s.Pop(); !ok || v != 2 {
		t.Errorf("Pop = (%d,%v), want (2,true) — LIFO", v, ok)
	}
	if v, ok := s.Pop(); !ok || v != 1 {
		t.Errorf("Pop = (%d,%v), want (1,true)", v, ok)
	}
	if s.Len() != 0 {
		t.Errorf("Len = %d, want 0", s.Len())
	}
}

// Package phase3structs — Phase 3 solutions.
package phase3structs

import (
	"errors"
	"fmt"
	"math"
)

type Point struct {
	X, Y float64
}

// Returns a new Point instead of mutating: values are cheap to copy (16 bytes)
// and immutability makes the call site obvious.
func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }

// Hypot computes sqrt(x²+y²) without overflowing on large inputs.
func (p Point) Dist(q Point) float64 { return math.Hypot(p.X-q.X, p.Y-q.Y) }

// Pointer receiver. Go auto-takes the address for you at the call site, so
// `p.Scale(2)` on an addressable p compiles as `(&p).Scale(2)`.
func (p *Point) Scale(f float64) {
	p.X *= f
	p.Y *= f
}

// %g drops trailing zeros: 1.5 stays 1.5, -2.0 prints as -2.
// Note the VALUE receiver: fmt only finds String on *Point if you pass a *Point.
// Value receiver means both Point and *Point satisfy fmt.Stringer.
func (p Point) String() string { return fmt.Sprintf("(%g, %g)", p.X, p.Y) }

type Counter struct {
	n int
}

func (c *Counter) Inc()      { c.n++ }
func (c Counter) Value() int { return c.n }

// Index, do not range by value: `for _, c := range cs` binds a copy each
// iteration, so c.Inc() increments a temporary that is discarded.
// `for i := range cs { cs[i].Inc() }` addresses the real element.
func IncAll(cs []Counter) {
	for i := range cs {
		cs[i].Inc()
	}
}

type Base struct {
	ID int
}

func (b Base) Describe() string { return fmt.Sprintf("base #%d", b.ID) }

type User struct {
	Base
	Name string
}

// Embedding is composition, not inheritance: User.Describe does not "override"
// in the OO sense, it shadows the promoted name. The embedded method is still
// reachable, explicitly, as u.Base.Describe(). There is no virtual dispatch —
// a []Base built from Users would call Base.Describe, not this one.
func (u User) Describe() string {
	return fmt.Sprintf("user %s (%s)", u.Name, u.Base.Describe())
}

// Validate in the constructor so no invalid User can be built by the package's
// users. (Exported fields mean they can still zero it out — Go trusts callers.)
func NewUser(id int, name string) (*User, error) {
	if name == "" {
		return nil, errors.New("new user: empty name")
	}
	return &User{Base: Base{ID: id}, Name: name}, nil
}

type IntStack struct {
	items []int
}

func (s *IntStack) Push(v int) { s.items = append(s.items, v) }

// Reslicing drops the length but keeps the capacity, so the popped slot is
// reused by the next Push. With pointers or interfaces you would also zero the
// slot (`s.items[n] = nil`) so the GC can free what it referenced.
func (s *IntStack) Pop() (v int, ok bool) {
	n := len(s.items) - 1
	if n < 0 {
		return 0, false
	}
	v = s.items[n]
	s.items = s.items[:n]
	return v, true
}

func (s *IntStack) Len() int { return len(s.items) }

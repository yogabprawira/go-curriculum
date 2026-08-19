// Package phase3structs — Phase 3: structs, methods, pointers, embedding.
//
// Read first: A Tour of Go (Methods and interfaces, part 1) and Effective Go
// "Data" + "Embedding".
//
// Go has no classes and no inheritance. It has structs, methods on any named
// type, and embedding for composition. The one decision you make over and over
// is value receiver or pointer receiver — get that wrong and your mutations
// vanish into a copy.
//
// Run this phase: go test ./phase3structs
package phase3structs

// Point is a plain value type: comparable with ==, copied on assignment.
type Point struct {
	X, Y float64
}

// Add returns the component-wise sum. Value receiver: it does not mutate p.
func (p Point) Add(q Point) Point {
	panic("TODO: implement Point.Add")
}

// Dist returns the Euclidean distance between p and q.
// math.Hypot avoids the overflow you get from Sqrt(x*x + y*y).
func (p Point) Dist(q Point) float64 {
	panic("TODO: implement Point.Dist")
}

// Scale multiplies both fields by f, in place.
// Pointer receiver: a value receiver would scale a copy and lose it.
func (p *Point) Scale(f float64) {
	panic("TODO: implement Point.Scale")
}

// String makes Point a fmt.Stringer: "(1.5, -2)".
// Use fmt.Sprintf("(%g, %g)", ...). Never call fmt.Sprintf("%v", p) inside
// String — that recurses forever.
func (p Point) String() string {
	panic("TODO: implement Point.String")
}

// Counter is useful at its zero value: `var c Counter` is ready to use.
// Designing for a usable zero value is idiomatic Go (sync.Mutex, bytes.Buffer).
type Counter struct {
	n int
}

// Inc adds one. Pointer receiver — this mutates.
func (c *Counter) Inc() {
	panic("TODO: implement Counter.Inc")
}

// Value reads the count.
func (c Counter) Value() int {
	panic("TODO: implement Counter.Value")
}

// IncAll increments every counter in cs, in place.
// `for _, c := range cs { c.Inc() }` compiles and does nothing useful: the range
// variable is a copy. Index instead.
func IncAll(cs []Counter) {
	panic("TODO: implement IncAll")
}

// Base is embedded below. Its methods are promoted to the outer type.
type Base struct {
	ID int
}

// Describe returns "base #7" for ID 7.
func (b Base) Describe() string {
	panic("TODO: implement Base.Describe")
}

// User embeds Base (no field name) and adds a Name.
// u.ID works directly; so does u.Base.Describe().
type User struct {
	Base
	Name string
}

// Describe shadows the promoted Base.Describe and returns "user Ada (base #7)".
// Build the suffix by calling u.Base.Describe() — do not re-format the ID.
func (u User) Describe() string {
	panic("TODO: implement User.Describe")
}

// NewUser validates and returns a *User. An empty name is an error whose
// message contains "empty name". Returning a pointer signals "this has identity
// and may be mutated"; returning a value would signal "this is just data".
func NewUser(id int, name string) (*User, error) {
	panic("TODO: implement NewUser")
}

// IntStack is a LIFO stack. Zero value is an empty stack.
type IntStack struct {
	items []int
}

// Push appends v.
func (s *IntStack) Push(v int) {
	panic("TODO: implement IntStack.Push")
}

// Pop removes and returns the top element. ok is false when empty.
// Shrink the slice — do not leave the popped element reachable.
func (s *IntStack) Pop() (v int, ok bool) {
	panic("TODO: implement IntStack.Pop")
}

// Len reports how many items are stacked.
func (s *IntStack) Len() int {
	panic("TODO: implement IntStack.Len")
}

// Package phase4interfaces — Phase 4: interfaces, type switches, errors.
//
// Read first: Effective Go "Interfaces and methods", the Go blog "Error handling
// and Go" and "Working with Errors in Go 1.13".
//
// Interfaces in Go are satisfied implicitly: a type never says "implements". The
// interface belongs to the CONSUMER, so keep them small — io.Reader is one method.
// Errors are ordinary values; the whole machinery is errors.Is (identity),
// errors.As (type), and %w (wrapping).
//
// Run this phase: go test ./phase4interfaces
package phase4interfaces

// Shape is the classic two-method interface. Rect and Circle satisfy it just by
// having the methods — there is no `implements` keyword anywhere below.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rect is an axis-aligned rectangle.
type Rect struct{ W, H float64 }

// Circle has a radius.
type Circle struct{ R float64 }

func (r Rect) Area() float64      { panic("TODO: implement Rect.Area") }
func (r Rect) Perimeter() float64 { panic("TODO: implement Rect.Perimeter") }

func (c Circle) Area() float64      { panic("TODO: implement Circle.Area (use math.Pi)") }
func (c Circle) Perimeter() float64 { panic("TODO: implement Circle.Perimeter") }

// TotalArea sums the areas. It takes the interface, not the concrete types —
// that is the whole point: it works with shapes written after this function.
func TotalArea(shapes []Shape) float64 {
	panic("TODO: implement TotalArea")
}

// Describe reports on any value using a type switch, in this exact order:
//
//	nil              -> "nil"
//	int              -> "int 42"
//	string           -> `string "hi"`   (use %q)
//	error            -> "error: boom"
//	Shape            -> "shape with area 6.00"   (%.2f)
//	anything else    -> "unknown type float64"   (use %T)
//
// Order matters: a value can satisfy several cases, and the first match wins.
func Describe(v any) string {
	panic("TODO: implement Describe")
}

// ErrNotFound is a sentinel: callers compare against it with errors.Is, never
// by string matching. Declare it with errors.New.
var ErrNotFound error = nil // TODO: replace with errors.New("not found")

// Lookup returns m[key], or an error wrapping ErrNotFound when the key is
// absent. Wrap with %w and include the key: fmt.Errorf("lookup %q: %w", ...).
// errors.Is(err, ErrNotFound) must be true for the returned error.
func Lookup(m map[string]int, key string) (int, error) {
	panic("TODO: implement Lookup")
}

// ValidationError says which field failed and why.
// Pointer receiver on Error() is the convention: it makes *ValidationError the
// error type, so errors.As(&target) with a **ValidationError-shaped target works.
type ValidationError struct {
	Field string
	Msg   string
}

// Error formats as "age: must not be negative".
func (e *ValidationError) Error() string {
	panic("TODO: implement ValidationError.Error")
}

// ValidateAge returns nil for 0..150, otherwise a *ValidationError with
// Field "age" and Msg "must not be negative" (age < 0) or "must be at most 150".
func ValidateAge(age int) error {
	panic("TODO: implement ValidateAge")
}

// ValidateAll validates every age and returns ALL failures combined with
// errors.Join, or nil when every age is valid. errors.As must still find a
// *ValidationError inside the joined error.
func ValidateAll(ages []int) error {
	panic("TODO: implement ValidateAll")
}

// ParseAge parses s with strconv.Atoi and wraps any failure with %w so that
// errors.Is(err, strconv.ErrSyntax) still works through your message.
// A syntactically valid but out-of-range age must fail ValidateAge's rules too.
func ParseAge(s string) (int, error) {
	panic("TODO: implement ParseAge")
}

// MayFail returns a non-nil error only when fail is true.
// Write `return nil` on the success path — see TypedNil for why that matters.
func MayFail(fail bool) error {
	panic("TODO: implement MayFail")
}

// TypedNil deliberately demonstrates Go's most-reported gotcha: return a nil
// *ValidationError as an `error`.
//
//	var e *ValidationError
//	return e
//
// The result is NOT nil, because an interface value is (type, value) and the
// type half is set. This is why a function returning a concrete error type, or
// assigning a typed nil into an error variable, breaks every `if err != nil`.
func TypedNil() error {
	panic("TODO: implement TypedNil")
}

// ByLen sorts strings by length, then alphabetically for equal lengths.
// Implement sort.Interface: Len, Less, Swap. (slices.SortFunc is the modern
// answer; do it the old way once so you can read the stdlib.)
type ByLen []string

func (b ByLen) Len() int           { panic("TODO: implement ByLen.Len") }
func (b ByLen) Less(i, j int) bool { panic("TODO: implement ByLen.Less") }
func (b ByLen) Swap(i, j int)      { panic("TODO: implement ByLen.Swap") }

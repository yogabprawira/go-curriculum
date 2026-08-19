// Package phase4interfaces — Phase 4 solutions.
package phase4interfaces

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rect struct{ W, H float64 }
type Circle struct{ R float64 }

// Value receivers, so both Rect and *Rect satisfy Shape. With pointer receivers
// only *Rect would, and `[]Shape{Rect{}}` would not compile.
func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

// Accepting []Shape rather than []Rect is what makes this reusable. Nil ranges
// zero times, so the empty case needs no special handling.
func TotalArea(shapes []Shape) float64 {
	var total float64
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

// A type switch is the only way to recover the dynamic type from an `any`.
// Cases are tested top to bottom: `error` before `Shape` because a type could
// satisfy both, and `nil` first because a nil `any` matches no type case.
func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case error:
		return "error: " + x.Error()
	case Shape:
		return fmt.Sprintf("shape with area %.2f", x.Area())
	default:
		return fmt.Sprintf("unknown type %T", x)
	}
}

// A package-level sentinel. errors.New returns a distinct pointer every call,
// so identity comparison is meaningful and two "not found" errors from
// different packages never collide.
var ErrNotFound = errors.New("not found")

// %w records ErrNotFound in the chain; %v would flatten it to text and break
// errors.Is. Add context at each layer, wrap once, never log-and-return.
func Lookup(m map[string]int, key string) (int, error) {
	v, ok := m[key]
	if !ok {
		return 0, fmt.Errorf("lookup %q: %w", key, ErrNotFound)
	}
	return v, nil
}

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

// Returns `error`, not `*ValidationError`. Returning the concrete type is the
// classic bug: a nil *ValidationError assigned into an error is not nil.
func ValidateAge(age int) error {
	switch {
	case age < 0:
		return &ValidationError{Field: "age", Msg: "must not be negative"}
	case age > 150:
		return &ValidationError{Field: "age", Msg: "must be at most 150"}
	default:
		return nil
	}
}

// errors.Join drops nils and returns nil when nothing is left, so no length
// check is needed. The joined error implements Unwrap() []error, which is why
// errors.As and errors.Is can still see through it.
func ValidateAll(ages []int) error {
	var errs []error
	for _, a := range ages {
		errs = append(errs, ValidateAge(a))
	}
	return errors.Join(errs...)
}

// Two wraps: one for the parse, one for the range check. Each layer adds
// context without destroying what the layer below reported.
func ParseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse age %q: %w", s, err)
	}
	if err := ValidateAge(n); err != nil {
		return 0, fmt.Errorf("parse age %q: %w", s, err)
	}
	return n, nil
}

func MayFail(fail bool) error {
	if fail {
		return errors.New("it failed")
	}
	return nil // the literal nil — an untyped nil interface
}

// The trap, on purpose. An interface value is a (type, data) pair; here type is
// *ValidationError and data is nil, so the pair is not the zero interface.
// The fix is always the same: functions return `error`, and you never assign a
// concrete nil pointer into one.
func TypedNil() error {
	var e *ValidationError
	return e
}

type ByLen []string

func (b ByLen) Len() int      { return len(b) }
func (b ByLen) Swap(i, j int) { b[i], b[j] = b[j], b[i] }

// Less must be a strict weak ordering. The tie-break on content makes the sort
// deterministic — sort.Sort is not stable, so equal-length strings would
// otherwise land in an arbitrary order.
func (b ByLen) Less(i, j int) bool {
	if len(b[i]) != len(b[j]) {
		return len(b[i]) < len(b[j])
	}
	return b[i] < b[j]
}

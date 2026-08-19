package phase4interfaces

import (
	"errors"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestShapes(t *testing.T) {
	r := Rect{W: 2, H: 3}
	if r.Area() != 6 || r.Perimeter() != 10 {
		t.Errorf("Rect: area=%v perimeter=%v, want 6 and 10", r.Area(), r.Perimeter())
	}
	c := Circle{R: 1}
	if math.Abs(c.Area()-math.Pi) > 1e-9 || math.Abs(c.Perimeter()-2*math.Pi) > 1e-9 {
		t.Errorf("Circle: area=%v perimeter=%v", c.Area(), c.Perimeter())
	}
	if got := TotalArea([]Shape{r, c}); math.Abs(got-(6+math.Pi)) > 1e-9 {
		t.Errorf("TotalArea = %v, want %v", got, 6+math.Pi)
	}
	if got := TotalArea(nil); got != 0 {
		t.Errorf("TotalArea(nil) = %v, want 0", got)
	}
}

func TestDescribe(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{nil, "nil"},
		{42, "int 42"},
		{"hi", `string "hi"`},
		{errors.New("boom"), "error: boom"},
		{Rect{2, 3}, "shape with area 6.00"},
		{3.5, "unknown type float64"},
	}
	for _, c := range cases {
		if got := Describe(c.in); got != c.want {
			t.Errorf("Describe(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestLookup(t *testing.T) {
	m := map[string]int{"a": 1}
	if v, err := Lookup(m, "a"); err != nil || v != 1 {
		t.Fatalf("Lookup hit = (%d,%v), want (1,nil)", v, err)
	}
	_, err := Lookup(m, "zz")
	if err == nil {
		t.Fatal("Lookup miss must return an error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = false; wrap with %%w")
	}
	if !strings.Contains(err.Error(), "zz") {
		t.Errorf("error = %q, want it to name the missing key", err)
	}
}

func TestValidateAge(t *testing.T) {
	if err := ValidateAge(30); err != nil {
		t.Errorf("ValidateAge(30) = %v, want nil", err)
	}
	err := ValidateAge(-1)
	if err == nil {
		t.Fatal("ValidateAge(-1) must fail")
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("errors.As could not extract *ValidationError from %v", err)
	}
	if ve.Field != "age" {
		t.Errorf("Field = %q, want \"age\"", ve.Field)
	}
	if got := err.Error(); got != "age: must not be negative" {
		t.Errorf("Error() = %q, want \"age: must not be negative\"", got)
	}
	if err := ValidateAge(200); err == nil || !strings.Contains(err.Error(), "at most 150") {
		t.Errorf("ValidateAge(200) = %v, want a \"must be at most 150\" error", err)
	}
}

func TestValidateAll(t *testing.T) {
	if err := ValidateAll([]int{1, 2, 3}); err != nil {
		t.Errorf("ValidateAll(valid) = %v, want nil", err)
	}
	err := ValidateAll([]int{-1, 200, 30})
	if err == nil {
		t.Fatal("ValidateAll must report failures")
	}
	msg := err.Error()
	if !strings.Contains(msg, "must not be negative") || !strings.Contains(msg, "at most 150") {
		t.Errorf("joined error = %q, want both failures", msg)
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Error("errors.As must see through errors.Join")
	}
}

func TestParseAge(t *testing.T) {
	if n, err := ParseAge("42"); err != nil || n != 42 {
		t.Fatalf("ParseAge(\"42\") = (%d,%v), want (42,nil)", n, err)
	}
	_, err := ParseAge("abc")
	if err == nil {
		t.Fatal("ParseAge(\"abc\") must fail")
	}
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("errors.Is(err, strconv.ErrSyntax) = false; wrap the Atoi error with %%w")
	}
	if _, err := ParseAge("-5"); err == nil {
		t.Error("ParseAge(\"-5\") must fail ValidateAge's rules")
	}
}

func TestNilInterface(t *testing.T) {
	if err := MayFail(false); err != nil {
		t.Errorf("MayFail(false) = %v, want nil", err)
	}
	if err := MayFail(true); err == nil {
		t.Error("MayFail(true) must return an error")
	}
	// The gotcha: a nil *ValidationError stored in an error is not a nil error.
	if TypedNil() == nil {
		t.Error("TypedNil() should be non-nil: an interface holding a typed nil is not nil")
	}
	if reflect.ValueOf(TypedNil()).IsNil() != true {
		t.Error("...and yet the value inside it IS nil. That is the trap.")
	}
}

func TestByLen(t *testing.T) {
	xs := ByLen{"pear", "fig", "apple", "kiwi"}
	sort.Sort(xs)
	want := ByLen{"fig", "kiwi", "pear", "apple"}
	if !reflect.DeepEqual(xs, want) {
		t.Errorf("sorted = %v, want %v", xs, want)
	}
}

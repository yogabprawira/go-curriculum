package phase2collections

import (
	"reflect"
	"testing"
)

func TestClone(t *testing.T) {
	if got := Clone(nil); got != nil {
		t.Errorf("Clone(nil) = %v, want nil", got)
	}
	src := []int{1, 2, 3}
	dst := Clone(src)
	if !reflect.DeepEqual(dst, src) {
		t.Fatalf("Clone = %v, want %v", dst, src)
	}
	dst[0] = 99
	if src[0] != 1 {
		t.Error("Clone shares a backing array with its input; it must not")
	}
}

func TestMutateFirst(t *testing.T) {
	xs := []int{1, 2, 3}
	MutateFirst(xs)
	if xs[0] != 99 {
		t.Errorf("xs[0] = %d, want 99 — a slice argument is a view, not a copy", xs[0])
	}
	MutateFirst(nil) // must not panic
}

func TestConcat(t *testing.T) {
	a := make([]int, 2, 10) // spare capacity: the append trap
	a[0], a[1] = 1, 2
	b := []int{3, 4}
	got := Concat(a, b)
	if !reflect.DeepEqual(got, []int{1, 2, 3, 4}) {
		t.Fatalf("Concat = %v, want [1 2 3 4]", got)
	}
	got[0] = 99
	if a[0] != 1 {
		t.Error("Concat result aliases a; append(a, b...) reused a's spare capacity")
	}
}

func TestRemoveAt(t *testing.T) {
	if got := RemoveAt([]int{1, 2, 3, 4}, 1); !reflect.DeepEqual(got, []int{1, 3, 4}) {
		t.Errorf("RemoveAt(...,1) = %v, want [1 3 4]", got)
	}
	if got := RemoveAt([]int{1, 2, 3}, 2); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Errorf("RemoveAt(...,2) = %v, want [1 2]", got)
	}
	if got := RemoveAt([]int{1, 2}, 5); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Errorf("RemoveAt out of range = %v, want [1 2]", got)
	}
}

func TestFilter(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	if got := Filter([]int{1, 2, 3, 4}, even); !reflect.DeepEqual(got, []int{2, 4}) {
		t.Errorf("Filter = %v, want [2 4]", got)
	}
	if got := Filter([]int{1, 3}, even); len(got) != 0 {
		t.Errorf("Filter = %v, want empty", got)
	}
}

func TestDedup(t *testing.T) {
	got := Dedup([]int{3, 1, 3, 2, 1, 3})
	if !reflect.DeepEqual(got, []int{3, 1, 2}) {
		t.Errorf("Dedup = %v, want [3 1 2] (first occurrence order)", got)
	}
	if got := Dedup(nil); len(got) != 0 {
		t.Errorf("Dedup(nil) = %v, want empty", got)
	}
}

func TestChunk(t *testing.T) {
	got := Chunk([]int{1, 2, 3, 4, 5}, 2)
	want := [][]int{{1, 2}, {3, 4}, {5}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Chunk = %v, want %v", got, want)
	}
	if got := Chunk([]int{1}, 0); got != nil {
		t.Errorf("Chunk(size 0) = %v, want nil", got)
	}
}

func TestMatrix(t *testing.T) {
	m := Matrix(2, 3)
	if len(m) != 2 || len(m[0]) != 3 {
		t.Fatalf("Matrix(2,3) has shape %dx%d", len(m), len(m[0]))
	}
	m[0][0] = 7
	if m[1][0] != 0 {
		t.Error("rows share a backing array; allocate each row separately")
	}
}

func TestWordCount(t *testing.T) {
	got := WordCount("The the THE cat")
	want := map[string]int{"the": 3, "cat": 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("WordCount = %v, want %v", got, want)
	}
	if got := WordCount(""); len(got) != 0 {
		t.Errorf("WordCount(\"\") = %v, want empty", got)
	}
}

func TestSortedKeys(t *testing.T) {
	got := SortedKeys(map[string]int{"pear": 1, "apple": 2, "fig": 3})
	if !reflect.DeepEqual(got, []string{"apple", "fig", "pear"}) {
		t.Errorf("SortedKeys = %v, want [apple fig pear]", got)
	}
}

func TestInvert(t *testing.T) {
	got := Invert(map[string]int{"a": 1, "b": 2, "z": 1})
	want := map[int]string{1: "a", 2: "b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Invert = %v, want %v (smallest key wins a collision)", got, want)
	}
}

func TestSizes(t *testing.T) {
	b, r := Sizes("héllo")
	if b != 6 || r != 5 {
		t.Errorf("Sizes(\"héllo\") = (%d,%d), want (6,5)", b, r)
	}
	if b, r := Sizes(""); b != 0 || r != 0 {
		t.Errorf("Sizes(\"\") = (%d,%d), want (0,0)", b, r)
	}
}

func TestJoin(t *testing.T) {
	if got := Join([]string{"a", "b", "c"}, "-"); got != "a-b-c" {
		t.Errorf("Join = %q, want \"a-b-c\"", got)
	}
	if got := Join(nil, "-"); got != "" {
		t.Errorf("Join(nil) = %q, want \"\"", got)
	}
	if got := Join([]string{"solo"}, "-"); got != "solo" {
		t.Errorf("Join(one element) = %q, want \"solo\"", got)
	}
}

package treeset

import (
	"slices"
	"testing"

	"github.com/474420502/structure/compare"
)

func TestSetBasics(t *testing.T) {
	s := NewSet[int](compare.Any[int])
	if !s.Add(3) || !s.Add(1) || !s.Add(2) {
		t.Fatal("new keys should be added")
	}
	if s.Add(2) {
		t.Fatal("duplicate key should not be added")
	}
	if s.Len() != 3 || s.Empty() {
		t.Fatalf("Len = %d", s.Len())
	}
	if got := s.Values(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("Values = %v", got)
	}
	var keys []int
	for k := range s.All() {
		keys = append(keys, k)
	}
	if !slices.Equal(keys, []int{1, 2, 3}) {
		t.Fatalf("All = %v", keys)
	}
	if !s.Contains(2) || s.Contains(9) {
		t.Fatal("Contains mismatch")
	}
	if !s.Delete(2) || s.Delete(2) {
		t.Fatal("Delete should report presence only once")
	}
	if got := s.Values(); !slices.Equal(got, []int{1, 3}) {
		t.Fatalf("Values after Delete = %v", got)
	}
	s.Clear()
	if !s.Empty() || s.Len() != 0 {
		t.Fatal("Clear should empty the set")
	}
}

func TestSetOperations(t *testing.T) {
	build := func(values ...int) *Set[int] {
		s := NewSet[int](compare.Any[int])
		for _, v := range values {
			s.Add(v)
		}
		return s
	}

	u := build(1, 2).Union(build(2, 3))
	if got := u.Values(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("Union = %v", got)
	}
	i := build(1, 2, 3).Intersection(build(2, 4))
	if got := i.Values(); !slices.Equal(got, []int{2}) {
		t.Fatalf("Intersection = %v", got)
	}
	d := build(1, 2, 3).Difference(build(2))
	if got := d.Values(); !slices.Equal(got, []int{1, 3}) {
		t.Fatalf("Difference = %v", got)
	}
}

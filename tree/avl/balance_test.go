package avl

import (
	"testing"

	"github.com/474420502/structure/compare"
)

func TestDefaultBalanceTolerance(t *testing.T) {
	tree := New[int, int](compare.Any[int])
	tree.InsertIfAbsent(1, 1)
	tree.InsertIfAbsent(2, 2)
	if stats := tree.BenchmarkStats(); stats.SingleRotations != 0 || stats.DoubleRotations != 0 {
		t.Fatalf("classic AVL should not rotate at a height difference of 1, got %+v", stats)
	}

	strict := NewEx[int, int](compare.Any[int], 1)
	strict.InsertIfAbsent(1, 1)
	strict.InsertIfAbsent(2, 2)
	if stats := strict.BenchmarkStats(); stats.SingleRotations+stats.DoubleRotations == 0 {
		t.Fatalf("differenceHeight=1 should rotate at a height difference of 1, got %+v", stats)
	}
}

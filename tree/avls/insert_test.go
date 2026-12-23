package avls

import (
	"math/rand"
	"testing"

	"github.com/474420502/structure/compare"
)

func TestInsertIfAbsentRandomized(t *testing.T) {
	r := rand.New(rand.NewSource(20261224))
	tree := New[int, int](compare.Any[int])
	counts := make(map[int]int)
	total := 0

	for i := 0; i < 2000; i++ {
		key := r.Intn(100)
		switch i % 3 {
		case 0:
			tree.PutDuplicate(key, i)
			counts[key]++
			total++
		default:
			want := counts[key] == 0
			if got := tree.InsertIfAbsent(key, i); got != want {
				t.Fatalf("InsertIfAbsent(%d) = %v, want %v (existing=%d)", key, got, want, counts[key])
			}
			if want {
				counts[key]++
				total++
			}
		}
		if tree.Len() != total {
			t.Fatalf("Len = %d, want %d", tree.Len(), total)
		}
		tree.check()
	}

	observed := make(map[int]int)
	tree.Traverse(func(key, _ int) bool {
		observed[key]++
		return true
	})
	if len(observed) != len(counts) {
		t.Fatalf("observed %d keys, want %d", len(observed), len(counts))
	}
	for key, want := range counts {
		if observed[key] != want {
			t.Fatalf("key %d count = %d, want %d", key, observed[key], want)
		}
	}

	tree2 := New[int, int](compare.Any[int])
	if !tree2.InsertIfAbsent(7, 70) {
		t.Fatal("InsertIfAbsent should insert a missing key")
	}
	if tree2.InsertIfAbsent(7, 71) {
		t.Fatal("InsertIfAbsent should reject an existing key")
	}
	if got, ok := tree2.Get(7); !ok || got != 70 {
		t.Fatalf("Get(7) = (%d, %v), want (70, true)", got, ok)
	}
}

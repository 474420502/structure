package priority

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

	for key, want := range counts {
		if got := len(tree.Gets(key)); got != want {
			t.Fatalf("Gets(%d) len = %d, want %d", key, got, want)
		}
	}

	tree2 := New[int, string](compare.Any[int])
	if !tree2.InsertIfAbsent(7, "a") {
		t.Fatal("InsertIfAbsent should insert a missing key")
	}
	if tree2.InsertIfAbsent(7, "b") {
		t.Fatal("InsertIfAbsent should reject an existing key")
	}
	if got, ok := tree2.Get(7); !ok || got != "a" {
		t.Fatalf("Get(7) = (%q, %v), want (a, true)", got, ok)
	}
}

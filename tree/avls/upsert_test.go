package avls

import (
	"math/rand"
	"testing"

	"github.com/474420502/structure/compare"
)

func TestUpsertWithDuplicatesRandomized(t *testing.T) {
	r := rand.New(rand.NewSource(20261225))
	tree := New[int, int](compare.Any[int])
	counts := make(map[int]int)
	total := 0

	for i := 0; i < 2000; i++ {
		key := r.Intn(100)
		val := r.Intn(10000)
		switch i % 3 {
		case 0:
			tree.PutDuplicate(key, val)
			counts[key]++
			total++
		case 1:
			want := counts[key] == 0
			if got := tree.InsertIfAbsent(key, val); got != want {
				t.Fatalf("InsertIfAbsent(%d) = %v, want %v", key, got, want)
			}
			if want {
				counts[key]++
				total++
			}
		default:
			want := counts[key] > 0
			if got := tree.Upsert(key, val); got != want {
				t.Fatalf("Upsert(%d) = %v, want %v", key, got, want)
			}
			if !want {
				counts[key]++
				total++
			}
			if got, ok := tree.Get(key); !ok || got != val {
				t.Fatalf("after Upsert(%d, %d), Get = (%d, %v)", key, val, got, ok)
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
	for key, want := range counts {
		if observed[key] != want {
			t.Fatalf("key %d count = %d, want %d", key, observed[key], want)
		}
	}
}

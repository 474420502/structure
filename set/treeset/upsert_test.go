package treeset

import (
	"math/rand"
	"testing"

	"github.com/474420502/structure/compare"
)

func TestUpsertRandomized(t *testing.T) {
	r := rand.New(rand.NewSource(20261224))
	tree := New[int, int](compare.Any[int])
	want := make(map[int]int)

	for i := 0; i < 3000; i++ {
		key := r.Intn(500)
		val := r.Intn(10000)
		_, existed := want[key]
		if got := tree.Upsert(key, val); got != existed {
			t.Fatalf("Upsert(%d, %d) = %v, want %v", key, val, got, existed)
		}
		want[key] = val
		if got, ok := tree.Get(key); !ok || got != val {
			t.Fatalf("Get(%d) = (%d, %v), want (%d, true)", key, got, ok, val)
		}
		tree.check()
	}

	if tree.Len() != len(want) {
		t.Fatalf("Len = %d, want %d", tree.Len(), len(want))
	}

	for i := 0; i < 1000; i++ {
		key := r.Intn(500)
		if i%3 == 0 {
			_, existed := want[key]
			_, got := tree.Delete(key)
			if got != existed {
				t.Fatalf("Delete(%d) = %v, want %v", key, got, existed)
			}
			delete(want, key)
		} else {
			val := r.Intn(10000)
			_, existed := want[key]
			if got := tree.Upsert(key, val); got != existed {
				t.Fatalf("Upsert(%d, %d) = %v, want %v", key, val, got, existed)
			}
			want[key] = val
		}
		tree.check()
	}

	if tree.Len() != len(want) {
		t.Fatalf("Len after mixed ops = %d, want %d", tree.Len(), len(want))
	}
}

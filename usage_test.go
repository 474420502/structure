package structure

import (
	"iter"
	"slices"
	"testing"

	"github.com/474420502/structure/compare"
	"github.com/474420502/structure/map/orderedmap"
	"github.com/474420502/structure/queue/priority"
	"github.com/474420502/structure/tree/avl"
	"github.com/474420502/structure/tree/avls"
	"github.com/474420502/structure/tree/btree"
	"github.com/474420502/structure/tree/indextree"
	"github.com/474420502/structure/tree/rbtree"
	"github.com/474420502/structure/tree/skiplist"
	"github.com/474420502/structure/tree/treelist"
)

type stringMap interface {
	InsertIfAbsent(int, string) bool
	Get(int) (string, bool)
}

// TestFacade exercises the repository entry point: Of binds the comparator and
// each method chooses both the structure and the value type.
func TestFacade(t *testing.T) {
	cases := map[string]stringMap{
		"AVL":        Of(compare.Any[int]).AVL[string](),
		"AVLS":       Of(compare.Any[int]).AVLS[string](),
		"BTree":      Of(compare.Any[int]).BTree[string](),
		"RBTree":     Of(compare.Any[int]).RBTree[string](),
		"SkipList":   Of(compare.Any[int]).SkipList[string](),
		"TreeList":   Of(compare.Any[int]).TreeList[string](),
		"IndexTree":  Of(compare.Any[int]).IndexTree[string](),
		"Priority":   Of(compare.Any[int]).Priority[string](),
		"OrderedMap": Of(compare.Any[int]).OrderedMap[string](),
	}
	for name, m := range cases {
		if !m.InsertIfAbsent(1, "ok") {
			t.Fatalf("%s: Put should insert", name)
		}
		if v, ok := m.Get(1); !ok || v != "ok" {
			t.Fatalf("%s: got %q, %v", name, v, ok)
		}
	}

	ts := Of(compare.Any[int]).TreeSet[string]()
	ts.Add(1, "ok")
	if v, ok := ts.Get(1); !ok || v != "ok" {
		t.Fatalf("TreeSet: got %q, %v", v, ok)
	}
}

// TestPackageOf exercises the per-package generic method constructor.
func TestPackageOf(t *testing.T) {
	cases := map[string]stringMap{
		"avl":        avl.Of(compare.Any[int]).New[string](),
		"avls":       avls.Of(compare.Any[int]).New[string](),
		"btree":      btree.Of(compare.Any[int]).New[string](),
		"rbtree":     rbtree.Of(compare.Any[int]).New[string](),
		"skiplist":   skiplist.Of(compare.Any[int]).New[string](),
		"treelist":   treelist.Of(compare.Any[int]).New[string](),
		"indextree":  indextree.Of(compare.Any[int]).New[string](),
		"priority":   priority.Of(compare.Any[int]).New[string](),
		"orderedmap": orderedmap.Of(compare.Any[int]).New[string](),
	}
	for name, m := range cases {
		if !m.InsertIfAbsent(1, "ok") {
			t.Fatalf("%s: Put should insert", name)
		}
		if v, ok := m.Get(1); !ok || v != "ok" {
			t.Fatalf("%s: got %q, %v", name, v, ok)
		}
	}
}

func collectKeys(seq iter.Seq2[int, string]) []int {
	var keys []int
	for k := range seq {
		keys = append(keys, k)
	}
	return keys
}

// TestAllIteration verifies that All yields every ordered container in
// ascending key order and that stopping the loop stops the traversal.
func TestAllIteration(t *testing.T) {
	type ordered interface {
		All() iter.Seq2[int, string]
	}
	cases := map[string]ordered{
		"AVL":        Of(compare.Any[int]).AVL[string](),
		"AVLS":       Of(compare.Any[int]).AVLS[string](),
		"BTree":      Of(compare.Any[int]).BTree[string](),
		"RBTree":     Of(compare.Any[int]).RBTree[string](),
		"SkipList":   Of(compare.Any[int]).SkipList[string](),
		"TreeList":   Of(compare.Any[int]).TreeList[string](),
		"IndexTree":  Of(compare.Any[int]).IndexTree[string](),
		"Priority":   Of(compare.Any[int]).Priority[string](),
		"OrderedMap": Of(compare.Any[int]).OrderedMap[string](),
	}
	for name, o := range cases {
		// All containers embedded here expose Put either directly or through
		// their set-shaped API; use the map-shaped ones for insertion.
		m := o.(interface {
			InsertIfAbsent(int, string) bool
		})
		m.InsertIfAbsent(2, "b")
		m.InsertIfAbsent(1, "a")
		m.InsertIfAbsent(3, "c")
		if got := collectKeys(o.All()); !slices.Equal(got, []int{1, 2, 3}) {
			t.Fatalf("%s: All = %v, want [1 2 3]", name, got)
		}
		count := 0
		for range o.All() {
			count++
			if count == 2 {
				break
			}
		}
		if count != 2 {
			t.Fatalf("%s: early stop visited %d items, want 2", name, count)
		}
	}

	// TreeSet exposes Add rather than Put.
	ts := Of(compare.Any[int]).TreeSet[string]()
	ts.Add(2, "b")
	ts.Add(1, "a")
	ts.Add(3, "c")
	if got := collectKeys(ts.All()); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("TreeSet: All = %v, want [1 2 3]", got)
	}
}

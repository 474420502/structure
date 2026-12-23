package structure

import (
	"iter"
	"slices"
	"testing"

	"github.com/474420502/structure/compare"
	"github.com/474420502/structure/list/array_list"
	"github.com/474420502/structure/list/linked_list"
	"github.com/474420502/structure/map/hashmap"
	"github.com/474420502/structure/map/linkedhashmap"
	arrayqueue "github.com/474420502/structure/queue/linkedarray"
	listqueue "github.com/474420502/structure/queue/list"
	"github.com/474420502/structure/set/hashset"
	stackarray "github.com/474420502/structure/stack/array"
	stacklist "github.com/474420502/structure/stack/list"
	stacklistarray "github.com/474420502/structure/stack/listarray"
	"github.com/474420502/structure/tree/heap"
)

func collectSeq(seq iter.Seq[int]) []int {
	var out []int
	for v := range seq {
		out = append(out, v)
	}
	return out
}

func TestHashAndSequenceAll(t *testing.T) {
	hm := hashmap.New[int, int]()
	hm.InsertIfAbsent(1, 10)
	hm.InsertIfAbsent(2, 20)
	sum := 0
	for k, v := range hm.All() {
		sum += k + v
	}
	if sum != 33 {
		t.Fatalf("hashmap All sum = %d, want 33", sum)
	}

	lhm := linkedhashmap.New[int, int]()
	lhm.InsertIfAbsent(3, 30)
	lhm.InsertIfAbsent(1, 10)
	lhm.InsertIfAbsent(2, 20)
	var order []int
	for k := range lhm.All() {
		order = append(order, k)
	}
	if !slices.Equal(order, []int{3, 1, 2}) {
		t.Fatalf("linkedhashmap order = %v, want [3 1 2]", order)
	}

	hs := hashset.New[int]()
	hs.Add(1, 2, 3)
	count := 0
	for range hs.All() {
		count++
	}
	if count != 3 {
		t.Fatalf("hashset count = %d, want 3", count)
	}

	hp := heap.New[int](compare.Any[int])
	hp.Push(3)
	hp.Push(1)
	hp.Push(2)
	heapVals := collectSeq(hp.All())
	slices.Sort(heapVals)
	if !slices.Equal(heapVals, []int{1, 2, 3}) {
		t.Fatalf("heap All = %v, want [1 2 3]", heapVals)
	}

	al := arraylist.New[int](compare.Any[int])
	al.Push(1)
	al.Push(2)
	al.Push(3)
	if got := collectSeq(al.All()); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("array_list All = %v, want [1 2 3]", got)
	}

	ll := linkedlist.New[int](compare.Any[int])
	ll.Push(1)
	ll.Push(2)
	ll.Push(3)
	if got := collectSeq(ll.All()); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("linked_list All = %v, want [1 2 3]", got)
	}

	stacks := map[string]interface {
		Push(int)
		All() iter.Seq[int]
	}{
		"array":     stackarray.New[int](),
		"list":      stacklist.New[int](),
		"listarray": stacklistarray.New[int](),
	}
	for name, st := range stacks {
		st.Push(1)
		st.Push(2)
		if got := collectSeq(st.All()); !slices.Equal(got, []int{2, 1}) {
			t.Fatalf("%s All = %v, want [2 1]", name, got)
		}
	}

	queues := map[string]interface {
		PushBack(int)
		All() iter.Seq[int]
	}{
		"arrayqueue": arrayqueue.New[int](),
		"listqueue":  listqueue.New[int](),
	}
	for name, q := range queues {
		q.PushBack(1)
		q.PushBack(2)
		if got := collectSeq(q.All()); !slices.Equal(got, []int{1, 2}) {
			t.Fatalf("%s All = %v, want [1 2]", name, got)
		}
	}
}

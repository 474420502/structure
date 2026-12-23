package structure

import (
	"testing"

	"github.com/474420502/structure/compare"
)

func TestFacadeContainers(t *testing.T) {
	hm := HashMap[string, int]()
	if !hm.InsertIfAbsent("a", 1) {
		t.Fatal("HashMap should insert a missing key")
	}
	if v, ok := hm.Get("a"); !ok || v != 1 {
		t.Fatalf("HashMap.Get = %v, %v", v, ok)
	}

	lhm := LinkedHashMap[string, int]()
	lhm.InsertIfAbsent("a", 1)
	if v, ok := lhm.Get("a"); !ok || v != 1 {
		t.Fatalf("LinkedHashMap.Get = %v, %v", v, ok)
	}

	hs := HashSet[int]()
	hs.Add(1, 2)
	if !hs.Contains(2) || hs.Len() != 2 {
		t.Fatalf("HashSet = %v len=%d", hs.Values(), hs.Len())
	}

	stacks := map[string]interface {
		Push(int)
		Pop() (int, bool)
	}{
		"array":     ArrayStack[int](),
		"list":      ListStack[int](),
		"listarray": ListArrayStack[int](),
	}
	for name, st := range stacks {
		st.Push(7)
		if v, ok := st.Pop(); !ok || v != 7 {
			t.Fatalf("%s stack Pop = %v, %v", name, v, ok)
		}
	}

	queues := map[string]interface {
		PushBack(int)
		PopFront() (int, bool)
	}{
		"array": ArrayQueue[int](),
		"list":  ListQueue[int](),
	}
	for name, q := range queues {
		q.PushBack(1)
		q.PushBack(2)
		if v, ok := q.PopFront(); !ok || v != 1 {
			t.Fatalf("%s queue PopFront = %v, %v", name, v, ok)
		}
	}

	al := Of(compare.Any[int]).ArrayList()
	al.Push(1)
	if al.Len() != 1 {
		t.Fatalf("ArrayList Len = %d", al.Len())
	}

	ll := Of(compare.Any[int]).LinkedList()
	ll.Push(1)
	if ll.Len() != 1 {
		t.Fatalf("LinkedList Len = %d", ll.Len())
	}

	hp := Of(compare.Any[int]).Heap()
	hp.Push(2)
	hp.Push(1)
	if v, ok := hp.Top(); !ok || v != 1 {
		t.Fatalf("Heap Top = %v, %v", v, ok)
	}
}

func TestFacadeTreeSet(t *testing.T) {
	s := Of(compare.Any[int]).Set()
	if !s.Add(1) || s.Add(1) {
		t.Fatal("Set.Add should accept a new key once")
	}
	if !s.Contains(1) || s.Len() != 1 {
		t.Fatalf("Set = %v", s.Values())
	}
}

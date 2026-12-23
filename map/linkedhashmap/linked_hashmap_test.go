package linkedhashmap

import (
	"container/list"
	"fmt"
	"log"
	"testing"

	"github.com/474420502/random"
	"github.com/474420502/structure/compare"
	"github.com/474420502/structure/set/treeset"
)

func TestPush(t *testing.T) {
	lhm := New[int, int]()
	lhm.PushFront(1, 1)
	lhm.PushBack(2, 2)

	values := lhm.Values()
	if len(values) != 2 || values[0] != 1 || values[1] != 2 {
		t.Fatalf("Values = %v want [1 2]", values)
	}

	// 1 2
	lhm.PushFront(4, 4) // 4 1 2
	lhm.PushBack(3, 3)  // 4 1 2 3

	if lhm.String() != "[{4:4} {1:1} {2:2} {3:3}]" {
		t.Error(lhm.String())
	}

	lhm.InsertIfAbsent(5, 5)
	if lhm.String() != "[{4:4} {1:1} {2:2} {3:3} {5:5}]" {
		t.Error(lhm.String())
	}
}
func TestLinkedHashMapAlias(t *testing.T) {
	var lhm *LinkedHashMap[int, int] = New[int, int]()
	if lhm == nil {
		t.Fatal("New should return a usable LinkedHashMap alias")
	}

	lhm.InsertIfAbsent(1, 1)
	if value, ok := lhm.Get(1); !ok || value != 1 {
		t.Fatalf("LinkedHashMap alias should behave like LinkedHashmap, got (%v, %v)", value, ok)
	}
}

func TestBase(t *testing.T) {
	lhm := New[int, int]()
	for i := 0; i < 10; i++ {
		lhm.PushBack(i, i)
	}

	if lhm.Empty() {
		t.Error("why lhm Enpty, check it")
	}

	if lhm.Len() != 10 {
		t.Error("why lhm Size != 10, check it")
	}

	lhm.Clear()
	if !lhm.Empty() {
		t.Error("why lhm Clear not Empty, check it")
	}

	if lhm.Len() != 0 {
		t.Error("why lhm Size != 0, check it")
	}
}

func TestGet(t *testing.T) {
	lhm := New[int, int]()
	for i := 0; i < 10; i++ {
		lhm.PushBack(i, i)
	}

	for i := 0; i < 10; i++ {
		lhm.PushBack(i, i)
	}

	if lhm.Len() != 10 {
		t.Error("why lhm Size != 10, check it")
	}

	for i := 0; i < 10; i++ {
		if v, ok := lhm.Get(i); !ok || v != i {
			t.Error("ok is ", ok, " get value is ", v)
		}
	}
}

func TestRemove(t *testing.T) {
	lhm := New[int, int]()
	for i := 0; i < 10; i++ {
		lhm.PushBack(i, i)
	}

	var resultStr = "[{0:0} {1:1} {2:2} {3:3} {4:4} {5:5} {6:6} {7:7} {8:8} {9:9}]"
	var slices []Slice[int, int] = lhm.Slices()
	if fmt.Sprintf("%v", slices) != resultStr {
		t.Error(resultStr, fmt.Sprintf("%v", slices))
	}

	for i := 0; i < 10; i++ {
		if lhm.String() != resultStr {
			log.Println(lhm.String())
			t.Error(lhm.String(), resultStr)
		}

		lhm.Delete(i)
		if lhm.Len() != 9-i {
			t.Error("why lhm Size != ", uint(9-i), ", check it")
		}

		slices = slices[1:]
		resultStr = fmt.Sprintf("%v", slices)
	}

	if lhm.Len() != 0 {
		t.Error(lhm.Len())
	}

	for i := 0; i < 10; i++ {
		lhm.PushFront(i, i)
	}

	for i := 0; i < 10; i++ {
		if i >= 5 {
			lhm.Delete(i)
		}
	}

	if lhm.String() != "[{4:4} {3:3} {2:2} {1:1} {0:0}]" {
		t.Error(lhm.String())
	}

	// RemoveIndex [4 3 2 1 0]

}

func TestForce(t *testing.T) {
	rand := random.New()
	hm := New[int, int]()
	set := treeset.New[int, int](compare.Any[int])
	l := list.New()

	for n := 0; n < 2000; n++ {

		if !set.Empty() {
			panic("")
		}

		if !hm.Empty() {
			panic("")
		}

		for i := 0; i < 20; i++ {
			v := rand.Intn(20)
			if rand.Bool() {
				if hm.InsertIfAbsent(v, v) {
					l.PushBack(v)
				}
			} else {
				if hm.PushFront(v, v) {
					l.PushFront(v)
				}
			}
			set.Add(v, v)
		}

		for _, v := range set.Values() {
			if _, ok := hm.Get(v); !ok {
				log.Panicln(set.String())
			}
		}

		for _, k := range hm.Keys() {
			if ok := set.Contains(k); !ok {
				panic("")
			}
		}

		if set.Len() != hm.Len() {
			panic("")
		}

		for _, v := range hm.Values() {
			if ok := set.Contains(v); !ok {
				panic("")
			}
		}

		cur := l.Front()
		for _, v := range hm.Values() {
			if cur.Value != v {
				log.Panicln(cur.Value, v)
			}
			cur = cur.Next()
		}

		if cur != nil {
			panic("")
		}

		for i := 0; hm.Len() != 0 && i < 120; i++ {
			k := rand.Intn(100)
			if rand.OneOf64n(2) {
				if _, ok := hm.Delete(k); ok {
					cur := l.Front()
					for cur != nil {
						if cur.Value == k {
							l.Remove(cur)
							break
						}
						cur = cur.Next()
					}
				}
				set.Delete(k)
			}

			if rand.OneOf64n(3) {
				if rand.OneOf64n(2) {
					hm.InsertIfAbsent(k, k)
					set.Add(k, k)
				} else {
					hm.PushFront(k, k)
					set.Add(k, k)
				}
			}

			if set.Len() != hm.Len() {
				panic("")
			}

		}

		for _, k := range hm.Keys() {
			if ok := set.Contains(k); !ok {
				panic("")
			}
		}

		for _, v := range hm.Values() {
			if ok := set.Contains(v); !ok {
				panic("")
			}
		}

		hm.Clear()
		set.Clear()
		l = l.Init()
	}
}

func TestForceCover(t *testing.T) {
	log.SetFlags(log.Llongfile)
	rand := random.New()

	type KeyValue struct {
		Key   int
		Value int
		Elem  *list.Element
	}

	for n := 0; n < 2000; n++ {
		hm := New[int, int]()
		l := list.New()
		var m map[int]*KeyValue = make(map[int]*KeyValue)

		if !hm.Empty() {
			panic("")
		}

		for i := 0; i < 20; i++ {
			v := rand.Intn(20)
			if rand.Bool() {
				if !hm.SetBack(v, v) {
					kv := &KeyValue{Key: v, Value: v}
					kv.Elem = l.PushBack(kv)
					m[v] = kv
				} else {
					kv := m[v]
					kv.Value = v
					l.Remove(kv.Elem)
					kv.Elem = l.PushBack(kv)
				}
			} else {
				if !hm.SetFront(v, v) {
					kv := &KeyValue{Key: v, Value: v}
					kv.Elem = l.PushFront(kv)
					m[v] = kv
				} else {
					kv := m[v]
					kv.Value = v
					l.Remove(kv.Elem)
					kv.Elem = l.PushFront(kv)
				}
			}

		}

		cur := l.Front()
		// log.Println(hm.Values())
		for _, v := range hm.Values() {
			if cur.Value.(*KeyValue).Value != v {
				log.Panicln(cur.Value, v)
			}
			cur = cur.Next()
		}

		if cur != nil {
			panic("")
		}

		for i := 0; hm.Len() != 0 && i < 120; i++ {

			if rand.OneOf64n(2) {
				k := rand.Intn(100)
				if kv, ok := m[k]; ok {
					v, ok := hm.Delete(k)
					if !ok {
						panic("error")
					}
					l.Remove(kv.Elem)
					if kv.Value != v {
						log.Panicln("value should equal ", kv.Value, v)
					}

					delete(m, k)
				}
			}

			if rand.OneOf64n(4) {
				v := rand.Intn(100)
				if rand.Bool() {

					if !hm.SetBack(v, v) {
						kv := &KeyValue{Key: v, Value: v}
						kv.Elem = l.PushBack(kv)
						m[v] = kv
					} else {
						kv := m[v]
						kv.Value = v
						l.Remove(kv.Elem)
						kv.Elem = l.PushBack(kv)
					}
				} else {
					if !hm.SetFront(v, v) {
						kv := &KeyValue{Key: v, Value: v}
						kv.Elem = l.PushFront(kv)
						m[v] = kv
					} else {
						kv := m[v]
						kv.Value = v
						l.Remove(kv.Elem)
						kv.Elem = l.PushFront(kv)
					}
				}
			}

			cur = l.Front()
			for _, v := range hm.Values() {
				if cur.Value.(*KeyValue).Value != v {
					log.Panicln(cur.Value, v)
				}
				cur = cur.Next()
			}

			if rand.OneOf64n(2) {
				v := rand.Intn(100)
				if kv, ok := m[v]; ok {
					kv.Value = v + 1
					ok = hm.Upsert(v, v+1)
					if !ok {
						panic("hash set is error")
					}

					cur = l.Front()
					for _, v := range hm.Values() {
						if cur.Value.(*KeyValue).Value != v {
							log.Panicln(cur.Value, v)
						}
						cur = cur.Next()
					}
				} else {
					if hm.Upsert(v, v+1) == true {
						panic("")
					}
					kv := &KeyValue{Key: v, Value: v + 1}
					kv.Elem = l.PushBack(kv)
					m[v] = kv
				}
			}

		}

	}
}

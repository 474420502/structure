package avl

import (
	"log"
	"sort"
	"testing"

	random "github.com/474420502/random"
	"github.com/474420502/structure/compare"
	testutils "github.com/474420502/structure/internal/testutils"
)

func TestPutGet(t *testing.T) {
	tree := New[int, int](compare.Any[int])
	for i := 0; i < 100; i++ {
		tree.Upsert(i, i)
	}

	log.Println(tree.view())

	for i := 0; i < int(tree.Len()); i++ {
		if v, b := tree.Get(i); !b || v != i {
			t.Error("error", b, v)
		}
	}

	tree.Clear()
	for _, i := range testutils.TestedArray {
		tree.Upsert(i, i)
	}

	if int(tree.Len()) != len(testutils.TestedArray) {
		t.Error(tree.Values())
	}

	vs := tree.Values()
	if vs[0] != 1 || vs[int(tree.Len())-1] != 99 {
		t.Error(tree.Values())
	}
}

func TestRemove2(t *testing.T) {
	tree := New[int, int](compare.Any[int])
	for _, i := range testutils.TestedBigArray {
		if !tree.Upsert(i, i) {
			// log.Println("equal key", i)
		}
	}

	if int(tree.Len()) != len(testutils.TestedBigArray)-4 {
		t.Error(int(tree.Len()), tree.Values())
	}

	for _, v := range tree.Values() {
		tree.Delete(v)
	}

	if int(tree.Len()) != 0 {
		t.Error(tree.Values())
	}
}

func TestRemove1(t *testing.T) {
	tree := New[int, int](compare.Any[int])
	for _, i := range testutils.TestedArray {
		if !tree.Upsert(i, i) {
			// log.Println("equal key", i)
		}
	}

	if int(int(tree.Len())) != len(testutils.TestedArray) {
		t.Error(int(tree.Len()), tree.Values())
	}

	// log.Println(tree.debugString())
	for _, v := range tree.Values() {
		tree.Delete(v)
	}

	if int(tree.Len()) != 0 {
		t.Error(tree.Values())
	}
}

func TestForce(t *testing.T) {
	rand := random.New(t.Name())

	tree := New[int, int](compare.Any[int])
	for n := 0; n < 2000; n++ {

		var priority []int
		for i := 0; i < 100; i++ {
			v := rand.Intn(100)
			if tree.InsertIfAbsent(v, v) {
				priority = append(priority, v)
			}
		}

		if int(tree.Len()) != len(priority) {
			panic("")
		}

		sort.Slice(priority, func(i, j int) bool {
			return priority[i] < priority[j]
		})

		for i, v := range tree.Values() {
			if priority[i] != v {
				panic("")
			}
		}

		for i := 0; i < 40; i++ {

			v := rand.Intn(100)

			if _, ok := tree.Get(v); ok {

				rv, ok := tree.Delete(v)
				if !ok || rv != v {
					panic("")
				}

				if idx := sort.SearchInts(priority, v); idx == len(priority) {
					panic("")
				} else {
					priority = append(priority[:idx], priority[idx+1:]...)
				}

			}
		}

		var i = 0
		tree.Traverse(func(k int, v int) bool {
			if priority[i] != v {
				panic("")
			}
			i++
			return true
		})

		tree.Clear()

	}
}

// func TestCaseX(t *testing.T) {
// 	New[int,int](compare.TimeDescEx[time.Time])
// }

func BenchmarkPut(b *testing.B) {
	rand := random.New(1683721792150515321)

	tree := New[int, int](compare.Any[int])
	b.StopTimer()
	for i := 0; i < 10000; i++ {
		v := rand.Int()
		tree.InsertIfAbsent(v, v)
		// tree.check()
	}
	b.StartTimer()
	for i := 0; i < b.N; i++ {
		v := rand.Int()
		tree.InsertIfAbsent(v, v)
	}
	// b.Log(tree.rotateCount)
}

func BenchmarkRemove(b *testing.B) {
	rand := random.New(1683721792150515321)
	tree := New[int, int](compare.Any[int])
	var removelist []int
	var ri = 0

	for i := 0; i < b.N; i++ {
		if tree.Len() == 0 {
			b.StopTimer()
			removelist = nil
			ri = 0
			for i := 0; i < 100; i++ {
				v := rand.Intn(100)
				if tree.InsertIfAbsent(v, v) {
					removelist = append(removelist, v)
				}

				if i%25 == 0 {
					removelist = append(removelist, rand.Intn(100))
				}
				// tree.check()
			}
			b.StartTimer()
		}

		v := removelist[ri]
		tree.Delete(v)
		ri += 1
	}

}

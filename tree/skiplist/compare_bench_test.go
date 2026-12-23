package skiplist

import (
	"math/rand"
	"testing"
	"time"

	"github.com/474420502/structure/compare"
	"github.com/474420502/structure/tree/avl"
	"github.com/474420502/structure/tree/indextree"
	"github.com/474420502/structure/tree/rbtree"
	"github.com/474420502/structure/tree/treelist"
)

var sink interface{}
var sinkInt64Key int64
var sinkInt64Value int64

func newBenchDataWithSeed(size int, seed int64) []int64 {
	r := rand.New(rand.NewSource(seed))
	data := make([]int64, size)
	for i := 0; i < size; i++ {
		data[i] = r.Int63()
	}
	return data
}

func BenchmarkTreePut(b *testing.B) {
	b.Run("skiplist", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := New[int64, int64](compare.Any[int64])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(data[i], data[i])
		}
	})

	b.Run("treelist", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := treelist.New[int64, int64](compare.Any[int64])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(data[i], data[i])
		}
	})

	b.Run("indextree", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := indextree.New(compare.Any[int64])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(data[i], data[i])
		}
	})

	b.Run("avl", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := avl.New[int64, int64](compare.Any[int64])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(data[i], data[i])
		}
	})

	b.Run("rbtree", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := rbtree.New[int64, int64](compare.Any[int64])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(data[i], data[i])
		}
	})
}

func BenchmarkTreePutSequential(b *testing.B) {
	b.Run("skiplist", func(b *testing.B) {
		tree := New[int, int](compare.Any[int])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(i, i)
		}
	})

	b.Run("treelist", func(b *testing.B) {
		tree := treelist.New[int, int](compare.Any[int])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(i, i)
		}
	})

	b.Run("indextree", func(b *testing.B) {
		tree := indextree.New(compare.Any[int])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(i, i)
		}
	})

	b.Run("avl", func(b *testing.B) {
		tree := avl.New[int, int](compare.Any[int])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(i, i)
		}
	})

	b.Run("rbtree", func(b *testing.B) {
		tree := rbtree.New[int, int](compare.Any[int])
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink = tree.InsertIfAbsent(i, i)
		}
	})
}

func BenchmarkTreeGet(b *testing.B) {
	size := 100000
	data := newBenchDataWithSeed(size, 12345)

	sk := New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		sk.InsertIfAbsent(data[i], data[i])
	}

	tl := treelist.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		tl.InsertIfAbsent(data[i], data[i])
	}

	it := indextree.New(compare.Any[int64])
	for i := 0; i < size; i++ {
		it.InsertIfAbsent(data[i], data[i])
	}

	ta := avl.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		ta.InsertIfAbsent(data[i], data[i])
	}

	rb := rbtree.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		rb.InsertIfAbsent(data[i], data[i])
	}

	b.Run("skiplist", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink, _ = sk.Get(data[i%size])
		}
	})

	b.Run("treelist", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink, _ = tl.Get(data[i%size])
		}
	})

	b.Run("indextree", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink, _ = it.Get(data[i%size])
		}
	})

	b.Run("avl", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink, _ = ta.Get(data[i%size])
		}
	})

	b.Run("rbtree", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sink, _ = rb.Get(data[i%size])
		}
	})
}

func BenchmarkTreeRemove(b *testing.B) {
	b.Run("skiplist", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := New[int64, int64](compare.Any[int64])
		for i := 0; i < b.N; i++ {
			tree.InsertIfAbsent(data[i], data[i])
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tree.Delete(data[i])
		}
	})

	b.Run("treelist", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := treelist.New[int64, int64](compare.Any[int64])
		for i := 0; i < b.N; i++ {
			tree.InsertIfAbsent(data[i], data[i])
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tree.Delete(data[i])
		}
	})

	b.Run("indextree", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := indextree.New(compare.Any[int64])
		for i := 0; i < b.N; i++ {
			tree.InsertIfAbsent(data[i], data[i])
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tree.Delete(data[i])
		}
	})

	b.Run("avl", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := avl.New[int64, int64](compare.Any[int64])
		for i := 0; i < b.N; i++ {
			tree.InsertIfAbsent(data[i], data[i])
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tree.Delete(data[i])
		}
	})

	b.Run("rbtree", func(b *testing.B) {
		data := newBenchDataWithSeed(b.N, 12345)
		tree := rbtree.New[int64, int64](compare.Any[int64])
		for i := 0; i < b.N; i++ {
			tree.InsertIfAbsent(data[i], data[i])
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tree.Delete(data[i])
		}
	})
}

func BenchmarkTreeIterator(b *testing.B) {
	size := 100000
	data := newBenchDataWithSeed(size, 12345)

	sk := New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		sk.InsertIfAbsent(data[i], data[i])
	}

	tl := treelist.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		tl.InsertIfAbsent(data[i], data[i])
	}

	it := indextree.New(compare.Any[int64])
	for i := 0; i < size; i++ {
		it.InsertIfAbsent(data[i], data[i])
	}

	ta := avl.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		ta.InsertIfAbsent(data[i], data[i])
	}

	rb := rbtree.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		rb.InsertIfAbsent(data[i], data[i])
	}

	b.Run("skiplist", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := sk.Iterator()
			iter.SeekToFirst()
			for iter.Valid() {
				sink = iter.Value()
				iter.Next()
			}
		}
	})

	b.Run("treelist", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := tl.Iterator()
			iter.SeekToFirst()
			for iter.Valid() {
				sink = iter.Value()
				iter.Next()
			}
		}
	})

	b.Run("indextree", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := it.Iterator()
			iter.SeekToFirst()
			for iter.Valid() {
				sink = iter.Value()
				iter.Next()
			}
		}
	})

	b.Run("avl", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := ta.Iterator()
			iter.SeekToFirst()
			for iter.Valid() {
				sink = iter.Value()
				iter.Next()
			}
		}
	})

	b.Run("rbtree", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := rb.Iterator()
			iter.SeekToFirst()
			for iter.Valid() {
				sink = iter.Value()
				iter.Next()
			}
		}
	})
}

func BenchmarkTreeSeekGE(b *testing.B) {
	size := 100000
	data := newBenchDataWithSeed(size, 12345)

	sk := New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		sk.InsertIfAbsent(data[i], data[i])
	}

	tl := treelist.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		tl.InsertIfAbsent(data[i], data[i])
	}

	it := indextree.New(compare.Any[int64])
	for i := 0; i < size; i++ {
		it.InsertIfAbsent(data[i], data[i])
	}

	ta := avl.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		ta.InsertIfAbsent(data[i], data[i])
	}

	rb := rbtree.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		rb.InsertIfAbsent(data[i], data[i])
	}

	b.Run("skiplist", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := sk.Iterator()
			iter.SeekGE(data[i%size])
			if iter.Valid() {
				iter.Next()
				if iter.Valid() {
					sink = iter.Value()
				}
			}
		}
	})

	b.Run("treelist", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := tl.Iterator()
			iter.SeekGE(data[i%size])
			if iter.Valid() {
				iter.Next()
				if iter.Valid() {
					sink = iter.Value()
				}
			}
		}
	})

	b.Run("indextree", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := it.Iterator()
			iter.SeekGE(data[i%size])
			if iter.Valid() {
				iter.Next()
				if iter.Valid() {
					sink = iter.Value()
				}
			}
		}
	})

	b.Run("avl", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := ta.Iterator()
			iter.SeekGE(data[i%size])
			if iter.Valid() {
				iter.Next()
				if iter.Valid() {
					sink = iter.Value()
				}
			}
		}
	})

	b.Run("rbtree", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			iter := rb.Iterator()
			iter.SeekGE(data[i%size])
			if iter.Valid() {
				iter.Next()
				if iter.Valid() {
					sink = iter.Value()
				}
			}
		}
	})
}

func BenchmarkTreeIndex(b *testing.B) {
	size := 100000
	data := newBenchDataWithSeed(size, 12345)

	sk := New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		sk.InsertIfAbsent(data[i], data[i])
	}

	tl := treelist.New[int64, int64](compare.Any[int64])
	for i := 0; i < size; i++ {
		tl.InsertIfAbsent(data[i], data[i])
	}

	it := indextree.New(compare.Any[int64])
	for i := 0; i < size; i++ {
		it.InsertIfAbsent(data[i], data[i])
	}

	b.Run("skiplist", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			slice := sk.Index(int64(i % size))
			sinkInt64Key = slice.Key
			sinkInt64Value = slice.Value
		}
	})

	b.Run("treelist", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			slice := tl.Index(int64(i % size))
			sinkInt64Key = slice.Key
			sinkInt64Value = slice.Value
		}
	})

	b.Run("indextree", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			sinkInt64Key, sinkInt64Value = it.Index(int64(i % size))
		}
	})
}

func TestTreeHeightCompare(t *testing.T) {
	sizes := []int{1000, 5000, 10000, 50000}
	seeds := []int64{12345, 67890}

	for _, size := range sizes {
		for _, seed := range seeds {
			data := newBenchDataWithSeed(size, seed)

			sk := New[int64, int64](compare.Any[int64])
			for i := 0; i < size; i++ {
				sk.InsertIfAbsent(data[i], data[i])
			}

			tl := treelist.New[int64, int64](compare.Any[int64])
			for i := 0; i < size; i++ {
				tl.InsertIfAbsent(data[i], data[i])
			}

			it := indextree.New(compare.Any[int64])
			for i := 0; i < size; i++ {
				it.InsertIfAbsent(data[i], data[i])
			}
			itStats := it.BenchmarkStats()

			ta := avl.New[int64, int64](compare.Any[int64])
			for i := 0; i < size; i++ {
				ta.InsertIfAbsent(data[i], data[i])
			}
			taH := int(ta.Height())

			t.Logf("size=%d seed=%d: skiplist[h=%d] treelist[h=%d] indextree[h=%d avg=%.2f rot/op=%.2f] avl[h=%d]",
				size, seed, sk.Height(), 0, itStats.Height, itStats.AvgDepth,
				float64(itStats.SingleRotations+itStats.DoubleRotations)/float64(size), taH)
		}
	}
}

func TestTreeOperations(t *testing.T) {
	data := newBenchDataWithSeed(10000, 12345)

	sk := New[int64, int64](compare.Any[int64])
	tl := treelist.New[int64, int64](compare.Any[int64])
	it := indextree.New(compare.Any[int64])
	ta := avl.New[int64, int64](compare.Any[int64])

	for i := 0; i < 5000; i++ {
		sk.InsertIfAbsent(data[i], data[i])
		tl.InsertIfAbsent(data[i], data[i])
		it.InsertIfAbsent(data[i], data[i])
		ta.InsertIfAbsent(data[i], data[i])
	}

	for i := 5000; i < 10000; i++ {
		sk.InsertIfAbsent(data[i], data[i])
		tl.InsertIfAbsent(data[i], data[i])
		it.InsertIfAbsent(data[i], data[i])
		ta.InsertIfAbsent(data[i], data[i])
	}

	t.Logf("skiplist size=%d", sk.Len())
	t.Logf("treelist size=%d", tl.Len())
	t.Logf("indextree size=%d", it.Len())
	t.Logf("avl size=%d", ta.Len())
}

func benchmarkSetTrees(size int) (*SkipList[int, int], *SkipList[int, int]) {
	tree1 := New[int, int](compare.Any[int])
	tree2 := New[int, int](compare.Any[int])

	for i := 0; i < size; i += 2 {
		tree1.InsertIfAbsent(i, i)
	}

	for i := 1; i < size; i += 2 {
		tree2.InsertIfAbsent(i, i)
	}

	for i := size / 4; i < size+size/4; i += 4 {
		tree1.InsertIfAbsent(i, i)
		tree2.InsertIfAbsent(i, i)
	}

	return tree1, tree2
}

func BenchmarkSetOperations(b *testing.B) {
	tree1, tree2 := benchmarkSetTrees(1 << 15)

	b.Run("intersection/skiplist", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			result := tree1.Intersection(tree2)
			if result.Len() == 0 {
				b.Fatal("unexpected empty intersection")
			}
		}
	})

	b.Run("union/skiplist", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			result := tree1.UnionSets(tree2)
			if result.Len() == 0 {
				b.Fatal("unexpected empty union")
			}
		}
	})

	b.Run("difference/skiplist", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			result := tree1.DifferenceSets(tree2)
			if result.Len() == 0 {
				b.Fatal("unexpected empty difference")
			}
		}
	})
}

func TestIteratorSeekForForce(t *testing.T) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	var data []int64

	for i := 0; i < 200000; i++ {
		data = append(data, r.Int63())
	}

	tree := New[int64, int64](compare.Any[int64])
	for _, v := range data {
		tree.InsertIfAbsent(v, v)
	}

	for i := 0; i < 10000; i++ {
		v := data[r.Intn(len(data))]
		iter := tree.Iterator()
		iter.SeekGE(v)
		if iter.Valid() {
			iter.Next()
		}
	}

	t.Log("skiplist", tree.Len())
}

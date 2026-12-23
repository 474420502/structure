// Package structure is the entry point for the repository's containers.
//
// Comparator-based containers are built from a bound comparator:
//
//	tree := structure.Of(compare.Any[int]).RBTree[string]()
//	list := structure.Of(compare.Any[int]).ArrayList()
//
// Comparator-free containers use package-level constructors:
//
//	set := structure.HashSet[int]()
//	q := structure.ArrayQueue[int]()
package structure

import (
	"github.com/474420502/structure/compare"
	"github.com/474420502/structure/list/array_list"
	"github.com/474420502/structure/list/linked_list"
	"github.com/474420502/structure/map/hashmap"
	"github.com/474420502/structure/map/linkedhashmap"
	"github.com/474420502/structure/map/orderedmap"
	arrayqueue "github.com/474420502/structure/queue/array"
	listqueue "github.com/474420502/structure/queue/list"
	"github.com/474420502/structure/queue/priority"
	"github.com/474420502/structure/set/hashset"
	"github.com/474420502/structure/set/treeset"
	arraystack "github.com/474420502/structure/stack/array"
	liststack "github.com/474420502/structure/stack/list"
	listarraystack "github.com/474420502/structure/stack/listarray"
	"github.com/474420502/structure/tree/avl"
	"github.com/474420502/structure/tree/avls"
	"github.com/474420502/structure/tree/btree"
	"github.com/474420502/structure/tree/heap"
	"github.com/474420502/structure/tree/indextree"
	"github.com/474420502/structure/tree/rbtree"
	"github.com/474420502/structure/tree/skiplist"
	"github.com/474420502/structure/tree/treelist"
)

// Factory binds a comparator to its key type. Choose the target structure and
// its element type with the Factory methods.
type Factory[K any] struct{ cmp compare.Compare[K] }

// Of binds cmp and fixes the key or element type K.
func Of[K any](cmp compare.Compare[K]) Factory[K] {
	return Factory[K]{cmp: cmp}
}

// AVL builds an AVL tree.
func (f Factory[K]) AVL[V any]() *avl.Tree[K, V] { return avl.New[K, V](f.cmp) }

// AVLS builds an AVL tree that keeps duplicate keys.
func (f Factory[K]) AVLS[V any]() *avls.Tree[K, V] { return avls.New[K, V](f.cmp) }

// BTree builds a generic B-tree.
func (f Factory[K]) BTree[V any]() *btree.Tree[K, V] { return btree.New[K, V](f.cmp) }

// RBTree builds a red-black tree.
func (f Factory[K]) RBTree[V any]() *rbtree.Tree[K, V] { return rbtree.New[K, V](f.cmp) }

// SkipList builds a concurrent skip list.
func (f Factory[K]) SkipList[V any]() *skiplist.SkipList[K, V] {
	return skiplist.New[K, V](f.cmp)
}

// TreeList builds a size-balanced tree with linked in-order pointers.
func (f Factory[K]) TreeList[V any]() *treelist.Tree[K, V] {
	return treelist.New[K, V](f.cmp)
}

// IndexTree builds a size-balanced tree that supports rank, index and split.
func (f Factory[K]) IndexTree[V any]() *indextree.Tree[K, V] {
	return indextree.NewWithValue[K, V](f.cmp)
}

// TreeSet builds an ordered set-shaped tree.
func (f Factory[K]) TreeSet[V any]() *treeset.Tree[K, V] { return treeset.New[K, V](f.cmp) }

// Set builds an ordered set of unique keys.
func (f Factory[K]) Set() *treeset.Set[K] { return treeset.NewSet[K](f.cmp) }

// Priority builds an ordered priority queue that keeps duplicate keys.
func (f Factory[K]) Priority[V any]() *priority.Queue[K, V] {
	return priority.New[K, V](f.cmp)
}

// OrderedMap builds an ordered map.
func (f Factory[K]) OrderedMap[V any]() *orderedmap.OrderedMap[K, V] {
	return orderedmap.New[K, V](f.cmp)
}

// ArrayList builds a dynamic array list ordered by the bound comparator.
func (f Factory[K]) ArrayList() *arraylist.ArrayList[K] {
	return arraylist.New[K](f.cmp)
}

// LinkedList builds a doubly linked list ordered by the bound comparator.
func (f Factory[K]) LinkedList() *linkedlist.LinkedList[K] {
	return linkedlist.New[K](f.cmp)
}

// Heap builds a binary heap ordered by the bound comparator.
func (f Factory[K]) Heap() *heap.Heap[K] { return heap.New[K](f.cmp) }

// HashMap builds an unordered hash map.
func HashMap[K comparable, V any]() *hashmap.HashMap[K, V] {
	return hashmap.New[K, V]()
}

// LinkedHashMap builds an insertion-ordered hash map.
func LinkedHashMap[K comparable, V any]() *linkedhashmap.LinkedHashMap[K, V] {
	return linkedhashmap.New[K, V]()
}

// HashSet builds an unordered hash set.
func HashSet[T comparable]() *hashset.HashSet[T] {
	return hashset.New[T]()
}

// ArrayStack builds a slice-backed stack.
func ArrayStack[T any]() *arraystack.Stack[T] { return arraystack.New[T]() }

// ListStack builds a linked-list stack.
func ListStack[T any]() *liststack.Stack[T] { return liststack.New[T]() }

// ListArrayStack builds a segmented stack backed by linked array blocks.
func ListArrayStack[T any]() *listarraystack.Stack[T] { return listarraystack.New[T]() }

// ArrayQueue builds a circular-array deque.
func ArrayQueue[T any]() *arrayqueue.ArrayQueue[T] { return arrayqueue.New[T]() }

// ListQueue builds a linked-list deque.
func ListQueue[T any]() *listqueue.ListQueue[T] { return listqueue.New[T]() }

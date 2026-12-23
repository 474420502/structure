// Package structure is the entry point for the repository's comparator-based
// containers.
//
// Bind a comparator to fix the key type, then choose the concrete structure and
// its value type with a generic method:
//
//	tree := structure.Of(compare.Any[int]).RBTree[string]()
//
// Hash containers, sequences and stacks do not take a comparator; import their
// packages directly (map/hashmap, map/linkedhashmap, set/hashset, list/*,
// stack/*, queue/linkedarray, queue/list, tree/heap).
package structure

import (
	"github.com/474420502/structure/compare"
	"github.com/474420502/structure/map/orderedmap"
	treequeue "github.com/474420502/structure/queue/priority"
	"github.com/474420502/structure/set/treeset"
	"github.com/474420502/structure/tree/avl"
	"github.com/474420502/structure/tree/avls"
	"github.com/474420502/structure/tree/btree"
	"github.com/474420502/structure/tree/indextree"
	"github.com/474420502/structure/tree/rbtree"
	"github.com/474420502/structure/tree/skiplist"
	"github.com/474420502/structure/tree/treelist"
)

// Factory binds a comparator to its key type. Choose the target structure and
// the value type with the Factory methods.
type Factory[K any] struct{ cmp compare.Compare[K] }

// Of binds cmp and fixes the key type K.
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

// Priority builds an ordered priority queue that keeps duplicate keys.
func (f Factory[K]) Priority[V any]() *treequeue.Tree[K, V] {
	return treequeue.New[K, V](f.cmp)
}

// OrderedMap builds an ordered map.
func (f Factory[K]) OrderedMap[V any]() *orderedmap.OrderedMap[K, V] {
	return orderedmap.New[K, V](f.cmp)
}

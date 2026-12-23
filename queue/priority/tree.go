package treequeue

import (
	"log"

	"github.com/474420502/structure/compare"
)

type Tree[KEY, VALUE any] struct {
	Center *Node[KEY, VALUE]

	Left  *Node[KEY, VALUE]
	Right *Node[KEY, VALUE]

	Compare compare.Compare[KEY]
	// hight       int
	zero VALUE
	// rotateCount int
}

// NewWith builds a container from a comparator and a prototype value. The
// prototype is not stored; it only lets the compiler infer VALUE so callers
// name the key type once:
//
//	t := priority.NewWith(compare.Any[int], "")
func NewWith[K any, V any](cmp compare.Compare[K], _ V) *Tree[K, V] {
	return New[K, V](cmp)
}

// Factory binds a comparator to its key type so the value type can be chosen
// with a method type argument instead of repeating the key type:
//
//	t := priority.Of(compare.Any[int]).New[string]()
type Factory[K any] struct{ cmp compare.Compare[K] }

// Of binds cmp and fixes the key type. Pick the value type with Factory.New.
func Of[K any](cmp compare.Compare[K]) Factory[K] {
	return Factory[K]{cmp: cmp}
}

// New builds a container whose value type is V.
func (f Factory[K]) New[V any]() *Tree[K, V] {
	return New[K, V](f.cmp)
}

func New[KEY, VALUE any](Compare compare.Compare[KEY]) *Tree[KEY, VALUE] {

	tree := &Tree[KEY, VALUE]{
		Center:  &Node[KEY, VALUE]{Size: 0},
		Compare: Compare,
	}

	tree.Center.Children[0] = tree.Center
	return tree
}

func (tree *Tree[KEY, VALUE]) Put(key KEY, value VALUE) bool {
	target, isExists := tree.put(tree.Center, 1, key)
	if isExists == 1 {
		return false
	}
	target.Value = value

	return true
}

// InsertIfAbsent inserts a value only when the key does not exist.
func (tree *Tree[KEY, VALUE]) InsertIfAbsent(key KEY, value VALUE) bool {
	if _, ok := tree.Get(key); ok {
		return false
	}
	tree.Put(key, value)
	return true
}

// Upsert sets the first matching value and reports whether an existing value was replaced.
func (tree *Tree[KEY, VALUE]) Upsert(key KEY, value VALUE) bool {
	if cur := tree.getfirst(key, tree.Center, 1, nil); cur != nil {
		cur.Value = value
		return true
	}
	tree.Put(key, value)
	return false
}

func (tree *Tree[KEY, VALUE]) Get(key KEY) (VALUE, bool) {
	cur := tree.getfirst(key, tree.Center, 1, nil)
	if cur == nil {
		return tree.zero, false
	}

	return cur.Value, true
}

// Gets get the key all values. contains the same key
func (tree *Tree[KEY, VALUE]) Gets(key KEY) (result []VALUE) {
	cur := tree.seekRoot(key, tree.getRoot())
	if cur == nil {
		return
	}
	tree.traverse(key, cur, &result)
	return result
}

func (tree *Tree[KEY, VALUE]) Index(idx int) VALUE {

	defer func() {
		if err := recover(); err != nil {
			log.Panicf("%v size: %d index: %d", errOutOfIndex, tree.Size(), idx)
		}
	}()

	if idx < 0 {
		return tree.index(tree.Size() + idx).Value
	}
	return tree.index(idx).Value
}

func (tree *Tree[KEY, VALUE]) Remove(key KEY) (VALUE, bool) {

	target := tree.removeLeft(key, tree.Center, 0, 1)
	if target != nil {
		return *target, true
	}
	return tree.zero, false
}

// Delete removes a key and returns the previous value when present.
func (tree *Tree[KEY, VALUE]) Delete(key KEY) (VALUE, bool) {
	return tree.Remove(key)
}

// RemoveIndex remove key value by index and return value that be removed
func (tree *Tree[KEY, VALUE]) RemoveIndex(index int) VALUE {
	defer func() {
		if err := recover(); err != nil {
			log.Panicf("%v size: %d index: %d", errOutOfIndex, tree.Size()+1, index)
		}
	}()

	cur := tree.Center
	var idx int = cur.Children[1].Children[0].getSize()

	if idx < 0 {
		return *tree.removeIndex(cur, 1, idx, tree.Size()+index)
	}
	return *tree.removeIndex(cur, 1, idx, index)
}

func (tree *Tree[KEY, VALUE]) PopHead() (VALUE, bool) {
	if tree.Size() == 0 {
		return tree.zero, false
	}

	parent := tree.Center
	cur := parent.Children[1]

	for cur.Children[0] != nil {
		cur.Size--
		parent = cur
		cur = cur.Children[0]
	}

	if parent == tree.Center {
		parent.Children[1] = cur.Children[1]
	} else {
		parent.Children[0] = cur.Children[1]
	}

	return cur.Value, true
}

func (tree *Tree[KEY, VALUE]) PopTail() (VALUE, bool) {
	if tree.Size() == 0 {
		return tree.zero, false
	}

	parent := tree.Center
	cur := parent.Children[1]

	for cur.Children[1] != nil {
		cur.Size--
		parent = cur
		cur = cur.Children[1]
	}

	parent.Children[1] = cur.Children[0]
	return cur.Value, true
}

func (tree *Tree[KEY, VALUE]) Clear() {
	tree.Center.Children[1] = nil
}

func (tree *Tree[KEY, VALUE]) Size() int {
	return getSize(tree.getRoot())
}

// Len returns the number of elements.
func (tree *Tree[KEY, VALUE]) Len() int {
	return tree.Size()
}

func (tree *Tree[KEY, VALUE]) Traverse(every func(KEY, VALUE) bool) {

	var traverse func(cur *Node[KEY, VALUE]) bool
	traverse = func(cur *Node[KEY, VALUE]) bool {
		if cur == nil {
			return true
		}
		if !traverse(cur.Children[0]) {
			return false
		}
		if !every(cur.Key, cur.Value) {
			return false
		}
		if !traverse(cur.Children[1]) {
			return false
		}
		return true
	}
	traverse(tree.getRoot())
}

func (tree *Tree[KEY, VALUE]) Values() []VALUE {
	if tree.Center.Children[1] == nil {
		return nil
	}
	result := make([]VALUE, 0, tree.Size())
	tree.Traverse(func(k KEY, v VALUE) bool {
		result = append(result, v)
		return true
	})
	return result
}

func (tree *Tree[KEY, VALUE]) Iterator() *Iterator[KEY, VALUE] {
	return newIterator(tree)
}

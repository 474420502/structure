package treeset

import (
	"bytes"
	"fmt"

	"github.com/474420502/structure/compare"
)

type Tree[KEY, VALUE any] struct {
	Center           *Node[KEY, VALUE]
	Compare          compare.Compare[KEY]
	size             uint
	zero             VALUE
	differenceHeight int8
	// rotateCount      int
	// free is a singly linked list of recycled nodes.
	free *Node[KEY, VALUE]
}

// NewWith builds a container from a comparator and a prototype value. The
// prototype is not stored; it only lets the compiler infer VALUE so callers
// name the key type once:
//
//	t := treeset.NewWith(compare.Any[int], "")
func NewWith[K any, V any](cmp compare.Compare[K], _ V) *Tree[K, V] {
	return New[K, V](cmp)
}

// Factory binds a comparator to its key type so the value type can be chosen
// with a method type argument instead of repeating the key type:
//
//	t := treeset.Of(compare.Any[int]).New[string]()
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
		Center:           &Node[KEY, VALUE]{Height: 0},
		Compare:          Compare,
		size:             0,
		differenceHeight: 2,
	}

	tree.Center.Children[0] = tree.Center
	return tree
}

func NewEx[KEY, VALUE any](Compare compare.Compare[KEY], differenceHeight int8) *Tree[KEY, VALUE] {

	tree := &Tree[KEY, VALUE]{
		Center:           &Node[KEY, VALUE]{Height: 0},
		Compare:          Compare,
		size:             0,
		differenceHeight: differenceHeight,
	}

	tree.Center.Children[0] = tree.Center
	return tree
}

func (tree *Tree[KEY, VALUE]) Set(key KEY, value VALUE) bool {
	target, isExists, _ := tree.put(tree.Center, 1, key)
	target.Key = key
	target.Value = value
	if !isExists {
		tree.size += 1
	}
	return !isExists
}

// Upsert sets the value and reports whether an existing value was replaced.
func (tree *Tree[KEY, VALUE]) Upsert(key KEY, value VALUE) bool {
	if cur := tree.get(key, tree.getRoot()); cur != nil {
		cur.Value = value
		return true
	}
	tree.Set(key, value)
	return false
}

func (tree *Tree[KEY, VALUE]) Add(key KEY, value VALUE) bool {
	target, isExists, _ := tree.put(tree.Center, 1, key)
	if !isExists {
		target.Value = value
		tree.size += 1
	}
	return !isExists
}

// InsertIfAbsent inserts a value only when the key does not exist.
func (tree *Tree[KEY, VALUE]) InsertIfAbsent(key KEY, value VALUE) bool {
	return tree.Add(key, value)
}

// Contains
func (set *Tree[KEY, VALUE]) Contains(item KEY) bool {
	if _, ok := set.Get(item); ok {
		return true
	}
	return false
}

func (tree *Tree[KEY, VALUE]) Get(key KEY) (VALUE, bool) {
	cur := tree.get(key, tree.getRoot())
	if cur == nil {
		return tree.zero, false
	}

	return cur.Value, true
}

func (set *Tree[KEY, VALUE]) Empty() bool {
	return set.Size() == 0
}

func (tree *Tree[KEY, VALUE]) Remove(key KEY) (VALUE, bool) {
	target, found, _ := tree.remove(key, tree.Center, 0, 1)
	if found {
		tree.size -= 1
		return target, true
	}
	return tree.zero, false
}

// Delete removes a key and returns the previous value when present.
func (tree *Tree[KEY, VALUE]) Delete(key KEY) (VALUE, bool) {
	return tree.Remove(key)
}

func (tree *Tree[KEY, VALUE]) Clear() {
	tree.Center.Children[1] = nil
	tree.size = 0
}

func (tree *Tree[KEY, VALUE]) Size() uint {
	return tree.size
}

// Len returns the number of elements.
func (tree *Tree[KEY, VALUE]) Len() int {
	return int(tree.size)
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
	if tree.size == 0 {
		return nil
	}
	result := make([]VALUE, 0, tree.size)
	tree.Traverse(func(k KEY, v VALUE) bool {
		result = append(result, v)
		return true
	})
	return result
}

func (tree *Tree[KEY, VALUE]) Height() int8 {
	if tree.size == 0 {
		return 0
	}
	return tree.getRoot().Height
}

func (tree *Tree[KEY, VALUE]) str(root *Node[KEY, VALUE], content *bytes.Buffer) {
	if root == nil {
		return
	}

	tree.str(root.Children[0], content)
	fmt.Fprintf(content, "%v ", root.Value)
	tree.str(root.Children[1], content)
}

func (tree *Tree[KEY, VALUE]) String() string {
	var content = bytes.NewBuffer(nil)
	content.WriteByte('[')

	tree.str(tree.getRoot(), content)

	buf := content.Bytes()

	if buf[len(buf)-1] == ' ' {
		buf[len(buf)-1] = ']'
	} else {
		buf = append(buf, ']')
	}

	return string(buf)
}

func (tree *Tree[KEY, VALUE]) Iterator() *Iterator[KEY, VALUE] {
	return newIterator(tree)
}

func (tree *Tree[KEY, VALUE]) Union(other *Tree[KEY, VALUE]) *Tree[KEY, VALUE] {
	tree.doUnion(other)
	return tree
}

func (tree *Tree[KEY, VALUE]) doUnion(other *Tree[KEY, VALUE]) {
	other.Traverse(func(k KEY, v VALUE) bool {
		tree.Set(k, v)
		return true
	})
}

func (tree *Tree[KEY, VALUE]) Intersection(other *Tree[KEY, VALUE]) *Tree[KEY, VALUE] {
	tree.retainAll(other)
	return tree
}

func (tree *Tree[KEY, VALUE]) retainAll(other *Tree[KEY, VALUE]) {
	var keys []KEY
	tree.Traverse(func(k KEY, v VALUE) bool {
		if !other.Contains(k) {
			keys = append(keys, k)
		}
		return true
	})
	for _, k := range keys {
		tree.Remove(k)
	}
}

func (tree *Tree[KEY, VALUE]) Difference(other *Tree[KEY, VALUE]) *Tree[KEY, VALUE] {
	tree.removeAll(other)
	return tree
}

func (tree *Tree[KEY, VALUE]) removeAll(other *Tree[KEY, VALUE]) {
	other.Traverse(func(k KEY, v VALUE) bool {
		tree.Remove(k)
		return true
	})
}

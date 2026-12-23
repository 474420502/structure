package orderedmap

import (
	"github.com/474420502/structure/compare"
	"github.com/474420502/structure/tree/indextree"
)

type OrderedMap[K any, V any] struct {
	tree *indextree.Tree[K, V]
}

// Factory binds a comparator to its key type so the value type can be chosen
// with a method type argument instead of repeating the key type:
//
//	t := orderedmap.Of(compare.Any[int]).New[string]()
type Factory[K any] struct{ cmp compare.Compare[K] }

// Of binds cmp and fixes the key type. Pick the value type with Factory.New.
func Of[K any](cmp compare.Compare[K]) Factory[K] {
	return Factory[K]{cmp: cmp}
}

// New builds a container whose value type is V.
func (f Factory[K]) New[V any]() *OrderedMap[K, V] {
	return New[K, V](f.cmp)
}

func New[K any, V any](comp compare.Compare[K]) *OrderedMap[K, V] {
	return &OrderedMap[K, V]{
		tree: indextree.NewWithValue[K, V](comp),
	}
}

// Len returns the number of elements.
func (m *OrderedMap[K, V]) Len() int {
	return int(m.tree.Len())
}

func (m *OrderedMap[K, V]) IsEmpty() bool {
	return m.tree.Len() == 0
}

func (m *OrderedMap[K, V]) Get(key K) (V, bool) {
	return m.tree.Get(key)
}

// InsertIfAbsent inserts a value only when the key does not exist.
func (m *OrderedMap[K, V]) InsertIfAbsent(key K, value V) bool {
	return m.tree.InsertIfAbsent(key, value)
}

// Upsert sets the value and reports whether an existing value was replaced.
func (m *OrderedMap[K, V]) Upsert(key K, value V) bool {
	return m.tree.Upsert(key, value)
}

// Delete removes a key and returns the previous value when present.
func (m *OrderedMap[K, V]) Delete(key K) (V, bool) {
	return m.tree.Delete(key)
}

func (m *OrderedMap[K, V]) Contains(key K) bool {
	_, ok := m.tree.Get(key)
	return ok
}

func (m *OrderedMap[K, V]) IndexOf(key K) int64 {
	return m.tree.IndexOf(key)
}

func (m *OrderedMap[K, V]) Index(index int64) (K, V) {
	return m.tree.Index(index)
}

func (m *OrderedMap[K, V]) RemoveIndex(index int64) (K, V, bool) {
	if index < 0 || index >= int64(m.tree.Len()) {
		return *new(K), *new(V), false
	}
	k, _ := m.tree.Index(index)
	v, ok := m.tree.RemoveIndex(index)
	if !ok {
		return *new(K), *new(V), false
	}
	return k, v, true
}

func (m *OrderedMap[K, V]) Keys() []K {
	var size int
	if m.tree.Len() > 0 {
		size = m.tree.Len()
	}
	result := make([]K, 0, size)
	m.tree.Traverse(func(k K, v V) bool {
		result = append(result, k)
		return true
	})
	return result
}

func (m *OrderedMap[K, V]) Values() []V {
	var size int
	if m.tree.Len() > 0 {
		size = m.tree.Len()
	}
	result := make([]V, 0, size)
	m.tree.Traverse(func(k K, v V) bool {
		result = append(result, v)
		return true
	})
	return result
}

func (m *OrderedMap[K, V]) Clear() {
	m.tree.Clear()
}

func (m *OrderedMap[K, V]) Iterator() *Iterator[K, V] {
	return &Iterator[K, V]{iter: m.tree.Iterator()}
}

type Iterator[K any, V any] struct {
	iter *indextree.Iterator[K, V]
}

func (iter *Iterator[K, V]) Valid() bool {
	return iter.iter.Valid()
}

func (iter *Iterator[K, V]) Key() K {
	return iter.iter.Key()
}

func (iter *Iterator[K, V]) Value() V {
	return iter.iter.Value()
}

func (iter *Iterator[K, V]) Index() int64 {
	return iter.iter.Index()
}

func (iter *Iterator[K, V]) SeekToFirst() {
	iter.iter.SeekToFirst()
}

func (iter *Iterator[K, V]) SeekToLast() {
	iter.iter.SeekToLast()
}

func (iter *Iterator[K, V]) SeekGE(key K) bool {
	return iter.iter.SeekGE(key)
}

func (iter *Iterator[K, V]) SeekGT(key K) bool {
	return iter.iter.SeekGT(key)
}

func (iter *Iterator[K, V]) SeekLE(key K) bool {
	return iter.iter.SeekLE(key)
}

func (iter *Iterator[K, V]) SeekLT(key K) bool {
	return iter.iter.SeekLT(key)
}

func (iter *Iterator[K, V]) SeekByIndex(index int64) {
	iter.iter.SeekByIndex(index)
}

func (iter *Iterator[K, V]) Next() {
	iter.iter.Next()
}

func (iter *Iterator[K, V]) Prev() {
	iter.iter.Prev()
}

func (iter *Iterator[K, V]) Clone() *Iterator[K, V] {
	return &Iterator[K, V]{iter: iter.iter.Clone()}
}

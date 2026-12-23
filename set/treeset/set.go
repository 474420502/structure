package treeset

import (
	"iter"

	"github.com/474420502/structure/compare"
)

// Set is an ordered set of unique keys.
type Set[T any] struct {
	tree *Tree[T, struct{}]
}

// NewSet builds an ordered set ordered by cmp.
func NewSet[T any](cmp compare.Compare[T]) *Set[T] {
	return &Set[T]{tree: New[T, struct{}](cmp)}
}

// Add inserts the key and reports whether it was new.
func (s *Set[T]) Add(key T) bool { return s.tree.InsertIfAbsent(key, struct{}{}) }

// Delete removes the key and reports whether it was present.
func (s *Set[T]) Delete(key T) bool {
	_, ok := s.tree.Delete(key)
	return ok
}

// Contains reports whether the key is in the set.
func (s *Set[T]) Contains(key T) bool { return s.tree.Contains(key) }

// Len returns the number of keys.
func (s *Set[T]) Len() int { return s.tree.Len() }

// Empty reports whether the set has no keys.
func (s *Set[T]) Empty() bool { return s.tree.Len() == 0 }

// Clear removes every key.
func (s *Set[T]) Clear() { s.tree.Clear() }

// Values returns the keys in ascending order.
func (s *Set[T]) Values() []T {
	result := make([]T, 0, s.tree.Len())
	s.tree.Traverse(func(k T, _ struct{}) bool {
		result = append(result, k)
		return true
	})
	return result
}

// All reports every key in ascending order.
func (s *Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		s.tree.Traverse(func(k T, _ struct{}) bool { return yield(k) })
	}
}

// Iterator returns an iterator over the keys.
func (s *Set[T]) Iterator() *Iterator[T, struct{}] { return s.tree.Iterator() }

// Union adds every key of other to s and returns s.
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	s.tree.Union(other.tree)
	return s
}

// Intersection keeps only keys also present in other and returns s.
func (s *Set[T]) Intersection(other *Set[T]) *Set[T] {
	s.tree.Intersection(other.tree)
	return s
}

// Difference removes every key present in other and returns s.
func (s *Set[T]) Difference(other *Set[T]) *Set[T] {
	s.tree.Difference(other.tree)
	return s
}

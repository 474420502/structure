package linkedlist

import "iter"

// All reports every element from front to back.
func (l *LinkedList[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		l.Traverse(func(v T) bool { return yield(v) })
	}
}

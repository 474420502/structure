package arraylist

import "iter"

// All reports every element in index order.
func (l *ArrayList[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		l.Traverse(func(_ uint, v T) bool { return yield(v) })
	}
}

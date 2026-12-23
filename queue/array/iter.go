package arrayqueue

import "iter"

// All reports every element from front to back.
func (queue *ArrayQueue[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		queue.Traverse(func(_ int64, v T) bool { return yield(v) })
	}
}

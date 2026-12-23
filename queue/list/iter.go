package listqueue

import "iter"

// All reports every element from front to back.
func (lq *ListQueue[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for e := lq.head; e != nil; e = e.next {
			if !yield(e.value) {
				return
			}
		}
	}
}

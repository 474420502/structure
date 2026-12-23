package heap

import "iter"

// All reports every element in internal order (not sorted).
func (h *Heap[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range h.elements[:h.size] {
			if !yield(v) {
				return
			}
		}
	}
}

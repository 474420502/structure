package listarraystack

import "iter"

// All reports every element from top to bottom (pop order).
func (as *Stack[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := as.top; n != nil; n = n.down {
			for i := n.cur; i >= 0; i-- {
				if !yield(n.elements[i]) {
					return
				}
			}
		}
	}
}

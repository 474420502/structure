package arraystack

import "iter"

// All reports every element from top to bottom (pop order).
func (st *Stack[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := len(st.element) - 1; i >= 0; i-- {
			if !yield(st.element[i]) {
				return
			}
		}
	}
}

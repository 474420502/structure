package liststack

import "iter"

// All reports every element from top to bottom.
func (ls *Stack[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for n := ls.top; n != nil; n = n.down {
			if !yield(n.value) {
				return
			}
		}
	}
}

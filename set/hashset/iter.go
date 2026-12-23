package hashset

import "iter"

// All reports every member in unspecified order.
func (set *HashSet[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for item := range set.hm {
			if !yield(item) {
				return
			}
		}
	}
}

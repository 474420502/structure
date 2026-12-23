package linkedhashmap

import "iter"

// All reports every key/value pair in insertion order.
func (lhmap *LinkedHashmap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for n := lhmap.head.next; n != lhmap.tail; n = n.next {
			if !yield(n.Key, n.Value) {
				return
			}
		}
	}
}

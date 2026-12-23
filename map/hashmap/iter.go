package hashmap

import "iter"

// All reports every key/value pair in unspecified order.
func (hm *HashMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for k, v := range hm.hm {
			if !yield(k, v) {
				return
			}
		}
	}
}

package orderedmap

import "iter"

// All reports every key/value pair in ascending key order.
func (m *OrderedMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		m.tree.Traverse(func(k K, v V) bool { return yield(k, v) })
	}
}

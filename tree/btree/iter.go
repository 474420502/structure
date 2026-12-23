package btree

import "iter"

// All reports every key/value pair in ascending key order.
func (t *Tree[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		t.Traverse(func(k K, v V) bool { return yield(k, v) })
	}
}

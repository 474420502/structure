package indextree

import "iter"

// All reports every key/value pair in ascending key order.
func (tree *Tree[KEY, VALUE]) All() iter.Seq2[KEY, VALUE] {
	return func(yield func(KEY, VALUE) bool) {
		tree.Traverse(func(k KEY, v VALUE) bool { return yield(k, v) })
	}
}

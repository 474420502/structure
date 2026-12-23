package skiplist

import "iter"

// All reports every key/value pair in ascending key order.
func (s *SkipList[KEY, VALUE]) All() iter.Seq2[KEY, VALUE] {
	return func(yield func(KEY, VALUE) bool) {
		s.Traverse(func(sl *Slice[KEY, VALUE]) bool { return yield(sl.Key, sl.Value) })
	}
}

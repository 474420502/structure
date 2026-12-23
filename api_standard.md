# API Standard

This is the collection contract for the repository. The legacy `Put`, `Set`,
`Remove`, and `Size` methods from earlier drafts have been removed; the names
below are the only key/value write and size methods.

## Key/value containers

Every ordered map, hash map, ordered map, and key/value set exposes:

- `Get(key) (value, ok)`
- `InsertIfAbsent(key, value) bool` — inserts only when the key is absent;
  returns `true` when inserted and `false` otherwise; an existing value is
  left unchanged.
- `Upsert(key, value) bool` — inserts or replaces so the key exists; returns
  `true` when an existing entry was replaced and `false` when a new entry was
  inserted.
- `Delete(key) (value, ok)` — removes the key when present and reports the
  previous value.
- `Len() int`
- `Clear()`
- `All() iter.Seq2[K, V]`

Duplicate-aware containers add `PutDuplicate`:

- `tree/avls.Tree.PutDuplicate(key, value) bool`
- `queue/priority.Queue.PutDuplicate(key, value) bool`
- `tree/skiplist.SkipList.PutDuplicate(key, value, callback) bool`
- `tree/treelist.Tree.PutDuplicate(key, value, callback) bool`

## Sets, lists, stacks, queues and heap

- `set/hashset`: `Add(items ...T)`, `Remove(items ...T)`, `Contains`, `Len`,
  `All`.
- `set/treeset`: `Set[T]` is an ordered set of unique keys (`Add`, `Delete`,
  `Contains`, `Len`, `All`, `Union`/`Intersection`/`Difference`, iterator).
  `Tree[K, V]` remains a key/value ordered container using the key/value
  contract above.
- Lists: `Push`, `PushFront`, `PushBack`, `PopFront`, `PopBack`, `Len`,
  `All`, and iterators.
- Stacks: `Push`, `Pop`, `Top`/`Peek`, `Len`, `All`.
- Queues: `PushBack`, `PushFront`, `PopFront`, `PopBack`, `Len`, `All`.
- `tree/heap`: `Push`, `Pop`, `Top`, `Len`, `All`.

## Iteration

Every container implements `All()` returning `iter.Seq` or `iter.Seq2`
(Go 1.23 range-over-func). Stopping the range stops the underlying traversal.

- ordered containers: ascending key order
- hash containers: unspecified order
- lists and queues: front to back
- stacks: top to bottom
- heap: internal order

## Construction

- `New[K, V](cmp)` names both type arguments explicitly.
- `Of(cmp).New[V]()` binds the comparator (fixing `K`) and chooses `V` with a
  method type argument (Go 1.27 generic methods).
- `structure.Of(cmp).RBTree[V]()` is the repository facade.

Hash containers take no comparator and use `New[K, V]()`. Single-type
containers infer their type argument directly.

## Comparator contract

Ordered containers share one comparator contract defined by
`compare.Compare[KEY]`:

- negative: `k1 < k2`
- positive: `k1 > k2`
- zero: `k1 == k2`

`compare.Any` and `compare.ArrayAny` are the preferred helpers. The legacy
`AnyEx` / `ArrayAnyEx` names remain as deprecated aliases. See
[compare/doc.md](./compare/doc.md).

## Ordered iterators

Ordered iterators provide `SeekToFirst`, `SeekToLast`, `SeekGE`, `SeekGT`,
`SeekLE`, `SeekLT`, `Next`, `Prev`, `Clone`, `Key`, `Value`, and
`Valid` (plus index helpers where the structure supports them).

Where a package's `Seek*` does not report exact-match status, it exposes
`SeekGEExact`, `SeekGTExact`, `SeekLEExact`, and `SeekLTExact` with the same
positioning plus an exact-match boolean.

## Applied scope

- maps: `map/hashmap`, `map/linkedhashmap`, `map/orderedmap`
- ordered containers: `tree/avl`, `tree/avls`, `tree/btree`, `tree/indextree`,
  `tree/rbtree`, `tree/skiplist`, `tree/treelist`
- sets: `set/hashset`, `set/treeset`
- queues: `queue/priority`, `queue/array`, `queue/list`
- sequences: `list/array_list`, `list/linked_list`, `stack/array`,
  `stack/list`, `stack/listarray`
- `tree/heap`

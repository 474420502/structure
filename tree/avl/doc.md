# avl

```go
import "github.com/474420502/structure/tree/avl"
```

`tree/avl` provides a generic ordered map backed by an AVL tree.

## Features

- generic `KEY` and `VALUE`
- strict or relaxed balancing via `NewEx`
- ordered lookup, insert, update, and removal
- standardized insert, upsert, delete, and size methods
- in-order traversal with iterators
- optional benchmark counters for rotation and shape analysis

## API Snapshot

- `New[KEY, VALUE any](comp compare.Compare[KEY]) *Tree[KEY, VALUE]`
- `NewEx[KEY, VALUE any](comp compare.Compare[KEY], differenceHeight int8) *Tree[KEY, VALUE]`
- `InsertIfAbsent(key KEY, value VALUE) bool`
- `Upsert(key KEY, value VALUE) bool`
- `Get(key KEY) (VALUE, bool)`
- `Delete(key KEY) (VALUE, bool)`
- `Traverse(func(KEY, VALUE) bool)`
- `Values() []VALUE`
- `Clear()`
- `Len() int`
- `All() iter.Seq2[KEY, VALUE]`
- `Height() int8`
- `Iterator() *Iterator[KEY, VALUE]`
- `ResetBenchmarkStats()`
- `BenchmarkStats() BenchmarkStats`

The iterator supports:

- `SeekToFirst`, `SeekToLast`
- `SeekGE`, `SeekGT`, `SeekLE`, `SeekLT`
- `Next`, `Prev`, `Clone`
- `Key`, `Value`, `Valid`

## Notes

- `InsertIfAbsent` is the preferred explicit name for insert-only writes.
- `Upsert` is the preferred explicit name for overwrite-or-create writes and returns whether an existing value was replaced.
- `Delete` and `Len` provide the preferred cross-package removal and size entry points for new code.
- The comparator follows the standard repository contract: negative means less-than, positive means greater-than, and zero means equal.
- The iterator `Seek*` methods already return the exact-match status directly. This package does not need separate `Seek*Exact` aliases.
- `New` uses the classic AVL tolerance: rotations start when the child heights differ by more than one. `NewEx` overrides that threshold; values below `2` make the tree stricter and larger values relax it.
- Example usage is available at [../../example/avl/main.go](../../example/avl/main.go).

## Validation

Behavior is covered by [avl_test.go](./avl_test.go) and [iterator_test.go](./iterator_test.go).
# structure

Generic data structures and search utilities for Go.

This repository contains multiple implementations of ordered trees, lists, stacks, queues, maps, sets, probabilistic filters, and graph search helpers. The root document is the project index. Performance comparison notes for `indextree` now live under `tree/indextree/`.

## Documentation Map

- Chinese overview: [readme_zh.md](./readme_zh.md)
- API standard draft: [api_standard.md](./api_standard.md)
- API migration strategy: [api_migration_strategy.md](./api_migration_strategy.md)
- API consistency review: [api_consistency_review.md](./api_consistency_review.md)
- Comparator contract: [compare/doc.md](./compare/doc.md)
- IndexTree benchmark summary: [tree/indextree/benchmark-comparison.md](./tree/indextree/benchmark-comparison.md)
- IndexTree benchmark summary in Chinese: [tree/indextree/benchmark-comparison.zh.md](./tree/indextree/benchmark-comparison.zh.md)
- Rotation analysis deep dive: [tree/indextree/rotation-analysis.md](./tree/indextree/rotation-analysis.md)
- Repository-level rotation notes: [tree/rotation-analysis.md](./tree/rotation-analysis.md)

## Module

```go
module github.com/474420502/structure
```

## Requirements

Go 1.27 or newer. The library uses generic methods (introduced in Go 1.27) for
the `Of(cmp).New[V]()` constructors.

It is tested with the latest Go 1.27 patch release; the `go` directive stays at
the language version `1.27` so consumers can choose their own patch toolchain.

## Comparator Contract

Ordered containers take a single `compare.Compare[KEY]` function: negative means less-than, positive means greater-than, and zero means equal. The same comparator can be passed to any tree, set, map, priority queue, heap, or list in the repository.

Use `compare.Any` for scalar keys and `compare.ArrayAny` for byte-slice or string keys. See [compare/doc.md](./compare/doc.md) for the full helper list.

## Generic Construction

Ordered containers are generic over the key and value types and accept the
comparator that fixes the key type. Two constructor forms are provided:

- `New[K, V](cmp)` names both type arguments explicitly.
- `Of(cmp).New[V]()` binds the comparator (fixing `K`) and chooses `V` with a
  method type argument. This uses Go 1.27 generic methods.

The repository root is a facade that collects the comparator-based containers
behind one import:

```go
import "github.com/474420502/structure"

rb := structure.Of(compare.Any[int]).RBTree[string]()
bt := structure.Of(compare.Any[int]).BTree[int]()
```

Per-package constructors remain available when only one package is imported:

```go
rb := rbtree.Of(compare.Any[int]).New[string]()
rb = rbtree.New[int, string](compare.Any[int]) // explicit alternative
```

The facade exposes `AVL`, `AVLS`, `BTree`, `RBTree`, `SkipList`, `TreeList`,
`IndexTree`, `TreeSet`, `Priority` and `OrderedMap`; each package exposes the
same `Of` factory.

Hash containers take no comparator and use `hashmap.New[K, V]()`,
`linkedhashmap.New[K, V]()` and `hashset.New[T]()`. Single-type containers
(`list/*`, `stack/*`, `queue/*`, `tree/heap`) infer their type argument
directly.

## Iteration

Every container implements `All()`, returning a Go 1.23 range-over-func
iterator, so ordinary `range` loops and the `iter` package work:

```go
for k, v := range tree.All() {
    fmt.Println(k, v)
}

for k := range tree.All() {
    if k > 100 {
        break // stops the traversal
    }
}
```

Ordered containers yield keys in ascending order; hash containers yield in
unspecified order; lists and queues yield front-to-back; stacks yield
top-to-bottom. The existing `Iterator()` and `Traverse()` APIs remain for
fine-grained control.

## Package Index

### Lists

| Package | Summary | Docs | Example |
|---------|---------|------|---------|
| `list/array_list` | Dynamic array list with random access, iterators, and circular iterators | [doc](./list/array_list/doc.md) | [example](./example/array_list/main.go) |
| `list/linked_list` | Doubly linked list with iterator and circular iterator support | [doc](./list/linked_list/doc.md) | [example](./example/linked_list/main.go) |

### Maps

| Package | Summary | Docs | Example |
|---------|---------|------|---------|
| `map/hashmap` | Basic hash map wrapper with legacy `Put`/`Set` plus standardized `InsertIfAbsent`/`Upsert` helpers | [doc](./map/hashmap/doc.md) | [example](./example/hashmap/main.go) |
| `map/linkedhashmap` | Ordered hash map with front/back relocation and standardized semantic write helpers | [doc](./map/linkedhashmap/doc.md) | [example](./example/linkedhashmap/main.go) |
| `map/orderedmap` | Ordered map built on `tree/indextree` with iterator, index access, and standardized semantic write helpers | [doc](./map/orderedmap/doc.md) | - |

### Queues

| Package | Summary | Docs | Example |
|---------|---------|------|---------|
| `queue/linkedarray` | Circular-array deque with front/back push-pop, indexed access, and traversal | [doc](./queue/linkedarray/doc.md) | - |
| `queue/list` | Doubly linked deque with explicit node handles for front/back iteration | [doc](./queue/list/doc.md) | - |
| `queue/priority` | Ordered priority queue backed by a size-balanced tree with duplicate-key support and standardized semantic helpers | [doc](./queue/priority/doc.md) | [example](./example/priority_queue/main.go) |

### Sets

| Package | Summary | Docs | Example |
|---------|---------|------|---------|
| `set/hashset` | Simple hash set for unordered membership tests | [doc](./set/hashset/doc.md) | - |
| `set/treeset` | Ordered tree set with AVL-style balancing, bidirectional iterators, and semantic alias helpers | [doc](./set/treeset/doc.md) | [example](./example/treeset/main.go) |

### Stacks

| Package | Summary | Docs | Example |
|---------|---------|------|---------|
| `stack/array` | Slice-backed LIFO stack | [doc](./stack/array/doc.md) | [example](./example/arraystack/main.go) |
| `stack/list` | Linked-list-backed LIFO stack | [doc](./stack/list/doc.md) | [example](./example/liststack/main.go) |
| `stack/listarray` | Segmented stack using linked array blocks | [doc](./stack/listarray/doc.md) | [example](./example/lastack/main.go) |

### Trees And Ordered Structures

| Package | Summary | Docs | Example |
|---------|---------|------|---------|
| `tree/avl` | Classic AVL tree with iterator support and semantic alias helpers | [doc](./tree/avl/doc.md) | [example](./example/avl/main.go) |
| `tree/avls` | Duplicate-key AVL variant with explicit insert-if-absent and upsert helpers | [doc](./tree/avls/doc.md) | - |
| `tree/btree` | Generic in-memory B-tree with high-fan-out nodes, 0-alloc inserts, and cache-friendly ordering | [doc](./tree/btree/doc.md) | - |
| `tree/heap` | Binary heap based on comparator ordering | [doc](./tree/heap/doc.md) | [example](./example/heap/main.go) |
| `tree/indextree` | Size-balanced ordered tree with rank/index operations, split/trim support, and semantic alias helpers | [doc](./tree/indextree/doc.md) | [example](./example/indextree/main.go) |
| `tree/rbtree` | Classic red-black tree with parent-linked nodes, iterator, and semantic alias helpers | [doc](./tree/rbtree/doc.md) | [example](./example/rbtree/main.go) |
| `tree/skiplist` | Concurrent skip list with iterator, index, trim, and set-operation helpers | [doc](./tree/skiplist/doc.md) | - |
| `tree/treelist` | Ordered map/tree list with linked ordering, range iterator, and set algebra | [doc](./tree/treelist/doc.md) | [example](./example/tree-treelist/main.go) |

### Filters

| Package | Summary | Docs | Example |
|---------|---------|------|---------|
| `filter/bloom` | Bloom filter with binary encode/decode helpers | [doc](./filter/bloom/doc.md) | [example](./example/bloom/main.go) |

### Graph Search

| Package | Summary | Docs | Example |
|---------|---------|------|---------|
| `graph/astar` | Grid-based A* search with pluggable neighbor, cost, and weight strategies | [doc](./graph/astar/doc.md) | - |

### Comparators

| Package | Summary | Docs | Example |
|---------|---------|------|---------|
| `compare` | Shared comparator contract and reusable key comparators | [doc](./compare/doc.md) | - |

## Recommended Starting Points

- For the best ordered-map throughput with cache-friendly iteration: `tree/btree`
- For a general ordered map with strong read/write performance and rank access: `tree/indextree`
- For an ordered map with a classic red-black tree: `tree/rbtree`
- For ordered iteration plus head/tail access: `tree/treelist`
- For concurrent ordered access: `tree/skiplist`
- For a conventional self-balancing BST: `tree/avl`
- For a simple unordered dictionary or set: `map/hashmap`, `set/hashset`

## Benchmarks And Analysis

The benchmark comparison that used to live in the root README is now scoped to `indextree` and related ordered trees:

- [tree/indextree/benchmark-comparison.md](./tree/indextree/benchmark-comparison.md)
- [tree/indextree/benchmark-comparison.zh.md](./tree/indextree/benchmark-comparison.zh.md)
- [tree/indextree/rotation-analysis.md](./tree/indextree/rotation-analysis.md)
- [tree/rotation-analysis.md](./tree/rotation-analysis.md)

## Running Tests

```bash
go test ./...
```

## Running Tree Benchmarks

```bash
go test -bench=. -benchmem ./tree/...
go test -bench=BenchmarkRotation -benchmem -count=3 ./...
```

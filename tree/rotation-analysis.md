# Rotation Analysis Notes

Date: 2026-12-24 (benchmark refresh; original analysis: 2026-03-26)

Scope:
- `tree/indextree`
- `tree/avl`
- `tree/rbtree`
- `rotation_compare_bench_test.go`

This document records the repository-level rotation benchmark harness and its
latest results for the current implementations. For the theory behind
IndexTree's size-based tolerance table see
[indextree/rotation-analysis.md](./indextree/rotation-analysis.md); for the
cross-structure summary see
[indextree/benchmark-comparison.md](./indextree/benchmark-comparison.md).

## Benchmark Design

`rotation_compare_bench_test.go` runs the same prefilled data and
workloads through IndexTree, AVL and RBTree adapters:

- `PutRandom`, `PutSequential`, `RemoveRandom`, `Mixed`
- `GetRandom`, `GetSequential`, `GetMixed`

Each adapter implements `BenchmarkStats()`. The harness reports throughput
(`ns/op`, `B/op`, `allocs/op`) together with `rot/op`,
`double/op`, `height`, `avg-depth`, `p50-depth` and
`p95-depth`.

Representative commands:

```bash
go test . -run '^$' -bench 'BenchmarkRotationCompare(PutRandom50k|PutSequential50k|RemoveRandom50k|Mixed50k)$' -benchmem -count=3
go test . -run '^$' -bench 'BenchmarkRotationCompareGet(Random|Sequential|Mixed)50k$' -benchmem -count=3
```

## Latest 50k Results

Environment: `AMD Ryzen 7 7700`, Go 1.27.1, Go default `-cpu=16`,
median of `-count=3`.

### PutRandom

| Implementation | ns/op | rot/op | double/op | height | avg-depth |
|----------------|-------|--------|-----------|--------|-----------|
| **indextree** | 879.7 | 0.474 | 0.226 | 25 | 20.00 |
| avl | 973.9 | 3.066 | 0.996 | 25 | 20.13 |
| rbtree | 800.5 | 0.582 | 0 | 25 | 20.23 |

### PutSequential

| Implementation | ns/op | rot/op | double/op | height | avg-depth |
|----------------|-------|--------|-----------|--------|-----------|
| **indextree** | 120.0 | 1.000 | 0 | 24 | 22.73 |
| avl | 165.2 | 3.487 | 1.944 | 24 | 22.41 |
| rbtree | 130.3 | 1.000 | 0 | 45 | 23.16 |

The `rbtree` height of `45` is caused by the suite's larger final
`b.N`; the 50k label is the preload size for this group, not the final
tree size.

### RemoveRandom

| Implementation | ns/op | rot/op | double/op | height | avg-depth |
|----------------|-------|--------|-----------|--------|-----------|
| **indextree** | 116.3 | 0.445 | 0.213 | 18 | 13.53 |
| avl | 172.7 | 5.080 | 1.571 | 18 | 14.21 |
| rbtree | 107.0 | 0.945 | 0 | 16 | 12.29 |

### Mixed

| Implementation | ns/op | rot/op | double/op | height | avg-depth |
|----------------|-------|--------|-----------|--------|-----------|
| **indextree** | 138.6 | 0.050 | 0.022 | 19 | 14.91 |
| avl | 166.5 | 0.828 | 0.250 | 19 | 15.12 |
| rbtree | 129.6 | 0.132 | 0 | 19 | 14.98 |

### Get workloads

| Implementation | GetRandom ns/op | GetSequential ns/op | GetMixed ns/op |
|----------------|-----------------|---------------------|----------------|
| indextree | 96.61 | 37.99 | 111.2 |
| avl | 94.83 | 37.71 | 108.9 |
| rbtree | 93.59 | 38.02 | 103.6 |

## Observations

- `indextree` performs the fewest (or tied-fewest) rotations in every write
  workload (0.474, 1.0, 0.445 and 0.05 rotations per operation; `rbtree` ties
  it at 1.0 on `PutSequential`).
- `rbtree` is the fastest option for random `Put`, `RemoveRandom`
  and `Mixed`, and it also leads the `GetRandom` and `GetMixed`
  workloads.
- `indextree` keeps the sequential-`Put` lead (120.0 ns versus
  130.3 ns for `rbtree` and 165.2 ns for `avl`).
- `avl` remains the most rotation-heavy implementation (about 3.1 to 5.1
  rotations per write operation), although its final heights stay close to
  `indextree`.
- Tree heights agree closely between `indextree` and `avl` in these
  workloads; `rbtree`'s `height=45` in `PutSequential` is the exception and is
  caused by the larger final `b.N`.

## Historical Note

The original version of this document investigated a separate `tree/itree`
implementation and compared it with `tree/indextree`. That package has
been removed from the repository; its A/B findings remain available in git
history. The current harness and tables cover the shipped structures only.

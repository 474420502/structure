# IndexTree Benchmark Comparison

This document keeps only same-harness, apples-to-apples benchmark results for `tree/indextree`. The repository root README now stays focused on project-wide navigation.

## Structures Compared

| Structure | Type | Description |
|-----------|------|-------------|
| **IndexTree** | BST | Self-balancing BST using size-based balancing |
| **TreeList** | BST | Self-balancing BST with bidirectional linked-list pointers |
| **AVL** | BST | Classic AVL tree with height-based balancing |
| **RBTree** | BST | Classic red-black tree with weaker balancing and lower rotation pressure |
| **SkipList** | Skip List | Concurrent skip list with `RWMutex` |

## Methodology

- Results are kept only when they share the same benchmark function, dataset/seed, preload size, and public API semantics
- Summary numbers below use the median of `-count=3` on `AMD Ryzen 7 7700` with Go's default `-cpu=16`; the latest refresh was collected on 2026-12-24 with Go 1.27.1
- Absolute timings move between runs; use the relative ordering and allocation columns here, and re-run the commands below on the target machine when precision matters
- Shared operation comparisons come from `tree/skiplist/compare_bench_test.go`
- Rotation statistics come from the repository-root `BenchmarkRotationCompare*` suite; this summary keeps the representative `50k` case only
- In the root rotation suite, `10k/20k/50k` labels are `prepSize`. For `PutSequential`, they shift the starting key range and do not represent different final tree sizes
- `RBTree` does not currently expose rank/index APIs, so it is excluded from `Index`-style comparisons
- Older rows that mixed preload sizes, lacked a same-harness `IndexTree` implementation, or relied on previously invalid near-zero `ns/op` output have been removed from the summary

---

## Results Summary

### 1. Shared CRUD Benchmarks

| Operation | IndexTree | TreeList | AVL | RBTree | SkipList | Winner |
|-----------|-----------|----------|-----|--------|----------|--------|
| Random Put | `839.9 ns` / `64 B` / `1 alloc` | `824.3 ns` / `64 B` / `1 alloc` | `931.7 ns` / `48 B` / `1 alloc` | `774.9 ns` / `48 B` / `1 alloc` | `1.512 us` / `64 B` / `2 allocs` | **RBTree** |
| Sequential Put | `86.88 ns` / `64 B` / `1 alloc` | `89.13 ns` / `64 B` / `1 alloc` | `110.1 ns` / `48 B` / `1 alloc` | `91.48 ns` / `48 B` / `1 alloc` | `895.3 ns` / `64 B` / `2 allocs` | **IndexTree** |
| Random Get | `138.5 ns` / `8 B` / `1 alloc` | `140.6 ns` / `8 B` / `1 alloc` | `135.7 ns` / `8 B` / `1 alloc` | `126.1 ns` / `8 B` / `1 alloc` | `370.2 ns` / `8 B` / `1 alloc` | **RBTree** |
| Random Remove | `765.3 ns` / `0 B` / `0 alloc` | `774.4 ns` / `0 B` / `0 alloc` | `1.026 us` / `0 B` / `0 alloc` | `771.8 ns` / `0 B` / `0 alloc` | `1.362 us` / `16 B` / `1 alloc` | **IndexTree ~= RBTree ~= TreeList** |

### 2. Ordered Access Benchmarks

| Operation | IndexTree | TreeList | AVL | RBTree | SkipList | Winner |
|-----------|-----------|----------|-----|--------|----------|--------|
| Iterator Traversal | `2.188 ms` / `800002 B` / `100000 allocs` | `1.359 ms` / `800001 B` / `100000 allocs` | `2.209 ms` / `800003 B` / `100000 allocs` | `1.825 ms` / `800003 B` / `100000 allocs` | `2.624 ms` / `800000 B` / `100000 allocs` | **TreeList** |
| SeekGE | `187.6 ns` / `7 B` / `0 alloc` | `150.6 ns` / `7 B` / `0 alloc` | `219.1 ns` / `7 B` / `0 alloc` | `154.9 ns` / `7 B` / `0 alloc` | `396.8 ns` / `7 B` / `0 alloc` | **TreeList ~= RBTree** |
| Index (100k preloaded keys) | `49.96 ns` / `0 B` / `0 alloc` | `46.98 ns` / `0 B` / `0 alloc` | N/A | N/A | `150.1 us` / `16 B` / `1 alloc` | **TreeList ~= IndexTree** |

Note: the current `SeekGE` benchmark measures the full public path of `Iterator()` + `SeekGE()` + `Next()`, not only the raw search step. After replacing the old stack-height setup with parent-pointer traversal, `IndexTree` no longer pays an iterator-construction penalty on this path.

Note: the current `Index` benchmark now drains both key and value into typed sinks, so the genericized `IndexTree` path is no longer penalized by interface boxing during result collection.

### 3. Rotation and Shape Profile (Representative 50k Case)

| Workload | IndexTree | AVL | RBTree | Takeaway |
|----------|-----------|-----|--------|----------|
| Random Put | `879.7 ns`, `0.4738 rot/op`, `0.2264 double/op`, `height=25`, `avgDepth=20.00` | `973.9 ns`, `3.066 rot/op`, `0.9964 double/op`, `height=25`, `avgDepth=20.13` | `800.5 ns`, `0.5821 rot/op`, `0 double/op`, `height=25`, `avgDepth=20.23` | `RBTree` remains the random-write baseline; `IndexTree` does fewer rotations (`0.4738` vs `0.5821`) but is still ~9% slower than `RBTree` |
| Sequential Put | `120 ns`, `1 rot/op`, `0 double/op`, `height=24`, `avgDepth=22.73` | `165.2 ns`, `3.487 rot/op`, `1.944 double/op`, `height=24`, `avgDepth=22.41` | `130.3 ns`, `1 rot/op`, `0 double/op`, `height=45`, `avgDepth=23.16` | `IndexTree` wins sequential writes; `IndexTree` and `RBTree` both perform one single rotation per insert while `AVL` does ~3.5; the `45` for `RBTree` still comes from the root suite's larger final `b.N` |
| Random Get | `96.61 ns`, `0 rot/op`, `height=20`, `avgDepth=14.92` | `94.83 ns`, `0 rot/op`, `height=19`, `avgDepth=15.18` | `93.59 ns`, `0 rot/op`, `height=19`, `avgDepth=14.96` | `RBTree` and `AVL` are marginally faster on point lookup; `IndexTree` stays within ~3% while still carrying rank metadata |
| Random Remove | `116.3 ns`, `0.4449 rot/op`, `0.2131 double/op`, `height=18`, `avgDepth=13.53` | `172.7 ns`, `5.08 rot/op`, `1.571 double/op`, `height=18`, `avgDepth=14.21` | `107 ns`, `0.9447 rot/op`, `0 double/op`, `height=16`, `avgDepth=12.29` | `RBTree` removes fastest; `IndexTree` stays close while doing ~11x fewer rotations than `AVL` |
| Mixed Workload | `138.6 ns`, `0.05 rot/op`, `0.0222 double/op`, `height=19`, `avgDepth=14.91` | `166.5 ns`, `0.8275 rot/op`, `0.2498 double/op`, `height=19`, `avgDepth=15.12` | `129.6 ns`, `0.1317 rot/op`, `0 double/op`, `height=19`, `avgDepth=14.98` | `RBTree` leads the mixed workload; `IndexTree` stays within ~7% of it while rebalancing much less |

---

## Interpretation

- `RBTree` remains the strongest random-write and point-lookup baseline: it wins random `Put` and random `Get` in the shared CRUD suite and shares the `SeekGE` lead with `TreeList`
- `IndexTree` keeps the sequential-`Put` lead and is effectively tied with `RBTree` and `TreeList` on random `Remove`; its fair `Index` access is now slightly behind `TreeList` (`49.96` vs `46.98 ns`), and its `SeekGE` is behind both `TreeList` and `RBTree`
- `TreeList` is the clearest ordered-traversal winner (`1.359 ms` vs `1.825 ms` for `RBTree`), edges `IndexTree` on the fair `Index` accessor, and is tied with `RBTree` on `SeekGE`
- In the rotation suite, `RBTree` is fastest for random `Put`, random `Remove`, and the mixed workload; `IndexTree` keeps the sequential-`Put` lead and performs far fewer rotations than `AVL`
- `AVL` remains the most rotation-heavy tree in write-intensive workloads, and `SkipList` remains the concurrency-safe option rather than the lowest-latency single-threaded structure
- `RBTree` does not need non-standard handling for monotone inserts; a direct sequential-insert regression test still keeps it within the theoretical red-black height bound

## Running The Benchmarks

```bash
go test -run '^$' -bench 'BenchmarkTree(Put|PutSequential|Get|Remove|Iterator|SeekGE|Index)$' -benchmem -count=3 ./tree/skiplist
go test . -run '^$' -bench 'BenchmarkRotationCompare(PutRandom50k|PutSequential50k|GetRandom50k|RemoveRandom50k|Mixed50k)$' -benchmem -count=3
```

## Related Documents

- [rotation-analysis.md](./rotation-analysis.md)
- [benchmark-comparison.zh.md](./benchmark-comparison.zh.md)
- [../rotation-analysis.md](../rotation-analysis.md)

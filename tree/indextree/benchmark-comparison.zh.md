# IndexTree 性能对比文档

本文档只保留同口径、可直接横向比较的 benchmark 结果。仓库根目录 README 只负责项目总览与导航。

## 对比结构

| 结构 | 类型 | 说明 |
|------|------|------|
| **IndexTree** | BST | 基于子树大小平衡的自平衡二叉搜索树 |
| **TreeList** | BST | 带双向链表顺序指针的自平衡树 |
| **AVL** | BST | 经典 AVL，高度平衡 |
| **RBTree** | BST | 经典红黑树，弱平衡、低旋转开销 |
| **SkipList** | 跳表 | 基于 `RWMutex` 的并发跳表 |

## 口径说明

- 只保留满足以下条件的结果: 同一个 benchmark 函数、相同数据集和随机种子、相同预加载规模、相同公开 API 语义
- 主表数字取 `-count=3` 的中位结果，当前机器为 `AMD Ryzen 7 7700`，Go 默认 `-cpu=16`；本刷新采集于 2026-12-24，使用 Go 1.27.1
- 绝对耗时会在不同运行之间波动；这里用于比较相对排序与分配情况，需要精确数字时请在目标机器上重跑下方命令
- 共享操作对比来自 `tree/skiplist/compare_bench_test.go`
- 旋转统计来自仓库根目录 `BenchmarkRotationCompare*`，这里只保留最有代表性的 `50k` 组
- 在根目录旋转 benchmark 中，`10k/20k/50k` 是 `prepSize`。对 `PutSequential` 而言，它只影响 key 起始偏移，不代表不同的最终树规模
- `RBTree` 当前不提供 rank/index API，因此不会出现在 `Index` 这类需要顺序排名接口的对比行里
- 旧版文档里那些混用了不同预加载规模、缺少同口径实现、或曾出现近似 `0 ns/op` 的历史行，已经从摘要中移除

---

## 结果摘要

### 1. 共享 CRUD 对比

| 操作 | IndexTree | TreeList | AVL | RBTree | SkipList | 最优 |
|------|-----------|----------|-----|--------|----------|------|
| 随机 Put | `839.9 ns` / `64 B` / `1 alloc` | `824.3 ns` / `64 B` / `1 alloc` | `931.7 ns` / `48 B` / `1 alloc` | `774.9 ns` / `48 B` / `1 alloc` | `1.512 us` / `64 B` / `2 allocs` | **RBTree** |
| 顺序 Put | `86.88 ns` / `64 B` / `1 alloc` | `89.13 ns` / `64 B` / `1 alloc` | `110.1 ns` / `48 B` / `1 alloc` | `91.48 ns` / `48 B` / `1 alloc` | `895.3 ns` / `64 B` / `2 allocs` | **IndexTree** |
| 随机 Get | `138.5 ns` / `8 B` / `1 alloc` | `140.6 ns` / `8 B` / `1 alloc` | `135.7 ns` / `8 B` / `1 alloc` | `126.1 ns` / `8 B` / `1 alloc` | `370.2 ns` / `8 B` / `1 alloc` | **RBTree** |
| 随机 Remove | `765.3 ns` / `0 B` / `0 alloc` | `774.4 ns` / `0 B` / `0 alloc` | `1.026 us` / `0 B` / `0 alloc` | `771.8 ns` / `0 B` / `0 alloc` | `1.362 us` / `16 B` / `1 alloc` | **IndexTree ~= RBTree ~= TreeList** |

### 2. 有序访问对比

| 操作 | IndexTree | TreeList | AVL | RBTree | SkipList | 最优 |
|------|-----------|----------|-----|--------|----------|------|
| 迭代遍历 | `2.188 ms` / `800002 B` / `100000 allocs` | `1.359 ms` / `800001 B` / `100000 allocs` | `2.209 ms` / `800003 B` / `100000 allocs` | `1.825 ms` / `800003 B` / `100000 allocs` | `2.624 ms` / `800000 B` / `100000 allocs` | **TreeList** |
| SeekGE | `187.6 ns` / `7 B` / `0 alloc` | `150.6 ns` / `7 B` / `0 alloc` | `219.1 ns` / `7 B` / `0 alloc` | `154.9 ns` / `7 B` / `0 alloc` | `396.8 ns` / `7 B` / `0 alloc` | **TreeList ~= RBTree** |
| Index（100k 预加载） | `49.96 ns` / `0 B` / `0 alloc` | `46.98 ns` / `0 B` / `0 alloc` | 不适用 | 不适用 | `150.1 us` / `16 B` / `1 alloc` | **TreeList ~= IndexTree** |

说明: 当前 `SeekGE` 基准测量的是“创建迭代器 + `SeekGE` + `Next`”这条完整公开 API 路径，而不是只测裸搜索步骤。改成基于 `Parent` 指针的前驱/后继迭代后，`IndexTree` 已经不再为这条路径支付额外的建迭代器开销。

说明: 当前 `Index` 基准会把 key/value 同时写入 typed sink，避免泛型化后的 `IndexTree` 因为结果收集阶段的 `interface{}` 装箱而被额外惩罚。

### 3. 旋转与树形统计（50k 代表组）

| 负载 | IndexTree | AVL | RBTree | 结论 |
|------|-----------|-----|--------|------|
| 随机 Put | `879.7 ns`，`0.4738 rot/op`，`0.2264 double/op`，`height=25`，`avgDepth=20.00` | `973.9 ns`，`3.066 rot/op`，`0.9964 double/op`，`height=25`，`avgDepth=20.13` | `800.5 ns`，`0.5821 rot/op`，`0 double/op`，`height=25`，`avgDepth=20.23` | `RBTree` 仍是随机写入基线；`IndexTree` 旋转更少（`0.4738` 对 `0.5821`），但仍比 `RBTree` 慢约 9% |
| 顺序 Put | `120 ns`，`1 rot/op`，`0 double/op`，`height=24`，`avgDepth=22.73` | `165.2 ns`，`3.487 rot/op`，`1.944 double/op`，`height=24`，`avgDepth=22.41` | `130.3 ns`，`1 rot/op`，`0 double/op`，`height=45`，`avgDepth=23.16` | `IndexTree` 在顺序写入上领先；`IndexTree` 与 `RBTree` 每次插入都只做一次单旋转，而 `AVL` 约为 3.5 次；`RBTree` 的 `45` 仍来自 root suite 更大的最终 `b.N` |
| 随机 Get | `96.61 ns`，`0 rot/op`，`height=20`，`avgDepth=14.92` | `94.83 ns`，`0 rot/op`，`height=19`，`avgDepth=15.18` | `93.59 ns`，`0 rot/op`，`height=19`，`avgDepth=14.96` | `RBTree` 与 `AVL` 在点查上略快；`IndexTree` 差距约 3%，同时仍携带 rank 元数据 |
| 随机 Remove | `116.3 ns`，`0.4449 rot/op`，`0.2131 double/op`，`height=18`，`avgDepth=13.53` | `172.7 ns`，`5.08 rot/op`，`1.571 double/op`，`height=18`，`avgDepth=14.21` | `107 ns`，`0.9447 rot/op`，`0 double/op`，`height=16`，`avgDepth=12.29` | `RBTree` 删除最快；`IndexTree` 紧跟其后，且旋转次数比 `AVL` 少约 11 倍 |
| 混合负载 | `138.6 ns`，`0.05 rot/op`，`0.0222 double/op`，`height=19`，`avgDepth=14.91` | `166.5 ns`，`0.8275 rot/op`，`0.2498 double/op`，`height=19`，`avgDepth=15.12` | `129.6 ns`，`0.1317 rot/op`，`0 double/op`，`height=19`，`avgDepth=14.98` | `RBTree` 在混合负载领先；`IndexTree` 与它相差约 7%，但重平衡次数少得多 |

---

## 结果解读

- `RBTree` 仍然是随机写入与点查的最强基线：共享 CRUD 中随机 `Put`、随机 `Get` 均最快，并与 `TreeList` 一起处于 `SeekGE` 领先位置
- `IndexTree` 保持顺序 `Put` 领先，随机 `Remove` 与 `RBTree`、`TreeList` 基本持平；公平口径的 `Index` 访问现在略慢于 `TreeList`（`49.96` 对 `46.98 ns`），`SeekGE` 也落后于 `TreeList` 与 `RBTree`
- `TreeList` 是最明确的顺序遍历赢家（`1.359 ms` 对 `RBTree` 的 `1.825 ms`），在公平 `Index` 访问上略微领先 `IndexTree`，`SeekGE` 则与 `RBTree` 持平
- 根级旋转套件中，`RBTree` 在随机 `Put`、随机 `Remove` 和混合负载最快；`IndexTree` 保持顺序 `Put` 领先，且旋转次数远少于 `AVL`
- `AVL` 仍是写入负载下旋转最多的树；`SkipList` 的定位仍是并发安全，而不是单线程最低延迟
- `RBTree` 不需要为单调插入做特殊处理；直接顺序插入回归测试仍让它保持在红黑树高度上界之内

## 运行基准

```bash
go test -run '^$' -bench 'BenchmarkTree(Put|PutSequential|Get|Remove|Iterator|SeekGE|Index)$' -benchmem -count=3 ./tree/skiplist
go test . -run '^$' -bench 'BenchmarkRotationCompare(PutRandom50k|PutSequential50k|GetRandom50k|RemoveRandom50k|Mixed50k)$' -benchmem -count=3
```

## 相关文档

- [rotation-analysis.md](./rotation-analysis.md)
- [benchmark-comparison.md](./benchmark-comparison.md)
- [../rotation-analysis.md](../rotation-analysis.md)

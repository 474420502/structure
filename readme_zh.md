# structure 数据结构总览

这是一个面向 Go 的数据结构与搜索工具仓库，包含有序树、列表、栈、队列、映射、集合、布隆过滤器以及 A* 搜索等实现。

根文档现在只负责项目总览和导航。`indextree` 的性能对比与旋转分析已经下沉到 `tree/indextree/` 目录下，避免主文档继续只服务单一实现。

## 文档导航

- 英文总览: [readme.md](./readme.md)
- API 标准草案: [api_standard.md](./api_standard.md)
- API 迁移策略: [api_migration_strategy.md](./api_migration_strategy.md)
- API 一致性审查: [api_consistency_review.md](./api_consistency_review.md)
- 比较器契约: [compare/doc.md](./compare/doc.md)
- IndexTree 基准对比: [tree/indextree/benchmark-comparison.md](./tree/indextree/benchmark-comparison.md)
- IndexTree 基准对比中文: [tree/indextree/benchmark-comparison.zh.md](./tree/indextree/benchmark-comparison.zh.md)
- IndexTree 旋转分析: [tree/indextree/rotation-analysis.md](./tree/indextree/rotation-analysis.md)
- 仓库级旋转分析记录: [tree/rotation-analysis.md](./tree/rotation-analysis.md)

## 模块路径

```go
module github.com/474420502/structure
```

## 环境要求

Go 1.27 及以上。库使用 Go 1.27 引入的泛型方法来实现 `Of(cmp).New[V]()` 构造器。

已在最新的 Go 1.27 补丁版本上验证；`go.mod` 只声明语言版本 `1.27`，不强制使用者下载特定补丁工具链。

## 比较器契约

所有有序容器统一使用同一个 `compare.Compare[KEY]` 契约：负数表示小于，正数表示大于，零表示相等。同一个比较器可以传给仓库中的任意树、集合、映射、优先队列、堆或线性表。

标量键使用 `compare.Any`，字节切片/字符串键使用 `compare.ArrayAny`。完整辅助函数列表见 [compare/doc.md](./compare/doc.md)。

## 泛型构造

有序容器对键和值类型泛型，并接收一个确定键类型的比较器。构造器提供两种写法：

- `New[K, V](cmp)`：显式书写两个类型参数。
- `Of(cmp).New[V]()`：先用比较器绑定键类型 `K`，再用方法类型参数选择 `V`。这是 Go 1.27 泛型方法带来的写法。

仓库根包是门面，把基于比较器的容器集中在一个入口：

```go
import "github.com/474420502/structure"

rb := structure.Of(compare.Any[int]).RBTree[string]()
bt := structure.Of(compare.Any[int]).BTree[int]()
```

只导入单个包时，也可以继续用各包构造器：

```go
rb := rbtree.Of(compare.Any[int]).New[string]()
rb = rbtree.New[int, string](compare.Any[int]) // 显式写法
```

门面提供 `AVL`、`AVLS`、`BTree`、`RBTree`、`SkipList`、`TreeList`、
`IndexTree`、`TreeSet`、`Priority`、`OrderedMap`；各包同样提供 `Of` 工厂。

哈希容器不使用比较器，写作 `hashmap.New[K, V]()`、
`linkedhashmap.New[K, V]()`、`hashset.New[T]()`。单类型容器
（`list/*`、`stack/*`、`queue/*`、`tree/heap`）直接推断类型参数。

## 迭代

每个容器都实现 `All()`，返回 Go 1.23 的 range-over-func 迭代器，可直接用
`range` 循环并配合 `iter` 包组合：

```go
for k, v := range tree.All() {
    fmt.Println(k, v)
}

for k := range tree.All() {
    if k > 100 {
        break // 停止遍历
    }
}
```

有序容器按键升序产出；哈希容器顺序未指定；列表与队列从前到后；栈从顶到底。
既有的 `Iterator()` 与 `Traverse()` 仍保留，用于需要精细控制的场景。

## 实现目录

### List

| 包 | 说明 | 文档 | 示例 |
|----|------|------|------|
| `list/array_list` | 基于动态数组的线性表，支持随机访问、迭代器和循环迭代器 | [doc](./list/array_list/doc.md) | [example](./example/array_list/main.go) |
| `list/linked_list` | 双向链表，支持迭代器和循环迭代器 | [doc](./list/linked_list/doc.md) | [example](./example/linked_list/main.go) |

### Map

| 包 | 说明 | 文档 | 示例 |
|----|------|------|------|
| `map/hashmap` | 基础哈希表封装，提供 `Put`、`Set`、`Get`，以及标准化 `InsertIfAbsent`、`Upsert`、`Delete`、`Len` | [doc](./map/hashmap/doc.md) | [example](./example/hashmap/main.go) |
| `map/linkedhashmap` | 保留插入顺序的哈希表，支持头尾移动与覆盖更新 | [doc](./map/linkedhashmap/doc.md) | [example](./example/linkedhashmap/main.go) |
| `map/orderedmap` | 基于 `tree/indextree` 的有序映射，支持迭代器、按索引访问和标准化写入 | [doc](./map/orderedmap/doc.md) | - |

### Queue

| 包 | 说明 | 文档 | 示例 |
|----|------|------|------|
| `queue/linkedarray` | 环形数组双端队列，支持头尾进出、按序号访问、遍历 | [doc](./queue/linkedarray/doc.md) | - |
| `queue/list` | 双向链表双端队列，`Front`/`Back` 返回节点句柄 | [doc](./queue/list/doc.md) | - |
| `queue/priority` | 基于大小平衡树的有序优先队列，支持重复键、迭代器与按索引删除 | [doc](./queue/priority/doc.md) | [example](./example/priority_queue/main.go) |

### Set

| 包 | 说明 | 文档 | 示例 |
|----|------|------|------|
| `set/hashset` | 无序哈希集合，适合快速成员判断 | [doc](./set/hashset/doc.md) | - |
| `set/treeset` | 基于 AVL 风格平衡树的有序集合，支持双向迭代与集合运算 | [doc](./set/treeset/doc.md) | [example](./example/treeset/main.go) |

### Stack

| 包 | 说明 | 文档 | 示例 |
|----|------|------|------|
| `stack/array` | 基于切片的栈 | [doc](./stack/array/doc.md) | [example](./example/arraystack/main.go) |
| `stack/list` | 基于链表的栈 | [doc](./stack/list/doc.md) | [example](./example/liststack/main.go) |
| `stack/listarray` | 由链式数组块组成的分段栈 | [doc](./stack/listarray/doc.md) | [example](./example/lastack/main.go) |

### Tree 与有序结构

| 包 | 说明 | 文档 | 示例 |
|----|------|------|------|
| `tree/avl` | 经典 AVL 平衡树，支持迭代器与语义别名 | [doc](./tree/avl/doc.md) | [example](./example/avl/main.go) |
| `tree/avls` | 支持重复键的 AVL 变体 | [doc](./tree/avls/doc.md) | - |
| `tree/btree` | 泛型内存 B 树，高扇出节点、插入 0 分配、遍历缓存友好 | [doc](./tree/btree/doc.md) | - |
| `tree/heap` | 基于比较器的二叉堆 | [doc](./tree/heap/doc.md) | [example](./example/heap/main.go) |
| `tree/indextree` | 以子树大小维持平衡的有序树，支持排名、索引、切分、裁剪 | [doc](./tree/indextree/doc.md) | [example](./example/indextree/main.go) |
| `tree/rbtree` | 经典红黑树，父指针节点、双向迭代器与语义别名 | [doc](./tree/rbtree/doc.md) | [example](./example/rbtree/main.go) |
| `tree/skiplist` | 带 `RWMutex` 的并发跳表，支持迭代器、索引、裁剪、集合运算 | [doc](./tree/skiplist/doc.md) | - |
| `tree/treelist` | 带链式顺序指针的有序树，支持范围迭代与集合运算 | [doc](./tree/treelist/doc.md) | [example](./example/tree-treelist/main.go) |

### Filter

| 包 | 说明 | 文档 | 示例 |
|----|------|------|------|
| `filter/bloom` | 支持序列化的布隆过滤器 | [doc](./filter/bloom/doc.md) | [example](./example/bloom/main.go) |

### Graph Search

| 包 | 说明 | 文档 | 示例 |
|----|------|------|------|
| `graph/astar` | 网格版 A* 搜索，支持自定义邻接、代价、权重策略 | [doc](./graph/astar/doc.md) | - |

### Comparator

| 包 | 说明 | 文档 | 示例 |
|----|------|------|------|
| `compare` | 共享比较器契约与可复用键比较函数 | [doc](./compare/doc.md) | - |

## 选型建议

- 需要最佳有序映射吞吐与缓存友好遍历: `tree/btree`
- 需要综合读写性能与排名能力: `tree/indextree`
- 需要经典红黑树实现的有序映射: `tree/rbtree`
- 需要顺序访问、头尾访问与范围迭代: `tree/treelist`
- 需要并发安全的有序结构: `tree/skiplist`
- 需要经典平衡二叉树: `tree/avl`
- 需要简单的无序映射/集合: `map/hashmap`、`set/hashset`

## 基准与分析文档

原来放在根目录 README 的性能对比内容已经移动到 `indextree` 专项文档：

- [tree/indextree/benchmark-comparison.md](./tree/indextree/benchmark-comparison.md)
- [tree/indextree/benchmark-comparison.zh.md](./tree/indextree/benchmark-comparison.zh.md)
- [tree/indextree/rotation-analysis.md](./tree/indextree/rotation-analysis.md)
- [tree/rotation-analysis.md](./tree/rotation-analysis.md)

## 运行测试

```bash
go test ./...
```

## 运行树结构基准

```bash
go test -bench=. -benchmem ./tree/...
go test -bench=BenchmarkRotation -benchmem -count=3 ./...
```

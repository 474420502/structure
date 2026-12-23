package priority

import (
	"log"
)

var errOutOfIndex = "out of index"
var errLowerGtHigh = "low is behind high"

func (tree *Queue[KEY, VALUE]) getRoot() *Node[KEY, VALUE] {
	return tree.Center.Children[1]
}

func (tree *Queue[KEY, VALUE]) put(parent *Node[KEY, VALUE], child int, key KEY) (target *Node[KEY, VALUE], isExists int) {

	cur := parent.Children[child]
	if cur == nil {
		target = newNode[KEY, VALUE]()
		target.Key = key
		parent.Children[child] = target
		if parent.Children[^child+2] == nil {
			return target, 0
		}
		return target, 2
	}

	cmp := tree.Compare(cur.Key, key)
	dir := 0
	if cmp <= 0 {
		dir = 1
	}

	target, isExists = tree.put(cur, dir, key)
	if isExists == 1 {
		return target, isExists
	}

	cur.Size++
	if cur.Size > 2 && isExists != 2 {
		tree.rebalance(parent, child)
	}

	return target, isExists
}

func (tree *Queue[KEY, VALUE]) putIfAbsent(parent *Node[KEY, VALUE], child int, key KEY) (target *Node[KEY, VALUE], isRebalance int, found bool) {
	cur := parent.Children[child]
	if cur == nil {
		target = newNode[KEY, VALUE]()
		target.Key = key
		parent.Children[child] = target
		if parent.Children[^child+2] == nil {
			return target, 0, false
		}
		return target, 2, false
	}

	cmp := tree.Compare(cur.Key, key)
	if cmp == 0 {
		return cur, 2, true
	}
	dir := 0
	if cmp < 0 {
		dir = 1
	}
	target, isRebalance, found = tree.putIfAbsent(cur, dir, key)
	if found {
		return target, isRebalance, true
	}
	cur.Size++
	if cur.Size > 2 && isRebalance != 2 {
		tree.rebalance(parent, child)
	}
	return target, isRebalance, false
}

func (tree *Queue[KEY, VALUE]) upsert(parent *Node[KEY, VALUE], child int, key KEY) (target *Node[KEY, VALUE], isRebalance int, found bool) {
	cur := parent.Children[child]
	if cur == nil {
		target = newNode[KEY, VALUE]()
		target.Key = key
		parent.Children[child] = target
		if parent.Children[^child+2] == nil {
			return target, 0, false
		}
		return target, 2, false
	}

	cmp := tree.Compare(cur.Key, key)
	if cmp == 0 {
		return tree.getfirst(key, cur, 0, cur), 2, true
	}
	dir := 0
	if cmp < 0 {
		dir = 1
	}
	target, isRebalance, found = tree.upsert(cur, dir, key)
	if found {
		return target, isRebalance, true
	}
	cur.Size++
	if cur.Size > 2 && isRebalance != 2 {
		tree.rebalance(parent, child)
	}
	return target, isRebalance, false
}

// 获取到根节点后遍历
func (tree *Queue[KEY, VALUE]) seekRoot(key KEY, cur *Node[KEY, VALUE]) *Node[KEY, VALUE] {
	if cur == nil {
		return nil
	}
	cmp := tree.Compare(cur.Key, key)
	if cmp == 0 {
		return cur
	}
	if cmp < 0 {
		return tree.seekRoot(key, cur.Children[1])
	}
	return tree.seekRoot(key, cur.Children[0])
}

// traverse
func (tree *Queue[KEY, VALUE]) traverse(key KEY, cur *Node[KEY, VALUE], result *[]VALUE) {
	if cur == nil {
		return
	}
	cmp := tree.Compare(cur.Key, key)
	if cmp == 0 {
		*result = append(*result, cur.Value)
		tree.traverse(key, cur.Children[0], result)
		tree.traverse(key, cur.Children[1], result)
	} else if cmp < 0 {
		tree.traverse(key, cur.Children[1], result)
	} else {
		tree.traverse(key, cur.Children[0], result)
	}
}

func (tree *Queue[KEY, VALUE]) getfirst(key KEY, parent *Node[KEY, VALUE], child int, sel *Node[KEY, VALUE]) *Node[KEY, VALUE] {
	cur := parent.Children[child]
	if cur == nil {
		return sel
	}

	cmp := tree.Compare(cur.Key, key)
	dir := 0
	if cmp == 0 {
		sel = cur
	} else if cmp < 0 {
		dir = 1
	}
	return tree.getfirst(key, cur, dir, sel)
}

func (tree *Queue[KEY, VALUE]) index(i int) *Node[KEY, VALUE] {

	cur := tree.getRoot()
	var idx int = cur.Children[0].getSize()
	for {
		if idx > i {

			cur = cur.Children[0]
			idx -= cur.Children[1].getSize() + 1
		} else if idx < i {

			cur = cur.Children[1]
			idx += cur.Children[0].getSize() + 1
		} else {
			return cur
		}
	}

}

func (tree *Queue[KEY, VALUE]) removeIndex(parent *Node[KEY, VALUE], child, idx, i int) (target *VALUE) {

	// cur := tree.getRoot()
	// var idx int = cur.Children[0].getSize()
	parent.Size--
	cur := parent.Children[child]
	if idx == i {

		if cur.Children[0] == nil {
			parent.Children[child] = cur.Children[1]
			return &cur.Value
		}

		if cur.Children[1] == nil {
			parent.Children[child] = cur.Children[0]
			return &cur.Value
		}

		var result = cur.Value
		target = &result

		replacer, _ := tree.neighboring(cur, child, ^child+2)
		cur.Key = replacer.Key
		cur.Value = replacer.Value
		cur.updateSize()
		tree.rebalance(parent, child)

		return target
	}

	if idx > i {
		// cur = cur.Children[0]
		idx -= cur.Children[0].Children[1].getSize() + 1
		return tree.removeIndex(cur, 0, idx, i)
	} else {
		// cur = cur.Children[1]
		idx += cur.Children[1].Children[0].getSize() + 1
		return tree.removeIndex(cur, 1, idx, i)
	}

}

func (tree *Queue[KEY, VALUE]) removeLeft(key KEY, grandpa *Node[KEY, VALUE], child2, child1 int) (target *VALUE) {
	parent := grandpa.Children[child2]
	cur := parent.Children[child1]

	if cur == nil {
		return nil
	}

	cmp := tree.Compare(cur.Key, key)
	if cmp == 0 {

		target := tree.removeLeft(key, parent, child1, 0)
		if target != nil {
			cur.Size--
			if cur != tree.Center {
				tree.rebalance(parent, child1)
			}
			return target
		}

		// remove 两种状态. 当前值不在底, 在底
		if cur.Children[0] == nil {
			parent.Children[child1] = cur.Children[1]
			return &cur.Value
		}

		if cur.Children[1] == nil {
			parent.Children[child1] = cur.Children[0]
			return &cur.Value
		}

		var result = cur.Value
		target = &result

		replacer, _ := tree.neighboring(cur, child1, ^child1+2)
		cur.Key = replacer.Key
		cur.Value = replacer.Value
		cur.updateSize()
		tree.rebalance(parent, child1)
		return target
	}

	dir := 0
	if cmp < 0 {
		dir = 1
	}

	target = tree.removeLeft(key, parent, child1, dir)
	if target != nil {
		cur.Size--
		if cur != tree.Center {
			tree.rebalance(parent, child1)
		}
	}

	return target
}

func (tree *Queue[KEY, VALUE]) neighboring(parent *Node[KEY, VALUE], child2, child1 int) (*Node[KEY, VALUE], bool) {
	cur := parent.Children[child2]
	sub := cur.Children[child1]

	if sub == nil {
		other := cur.Children[^child1+2]
		parent.Children[child2] = other
		return cur, true
	}

	result, isRebalance := tree.neighboring(cur, child1, child1)
	cur.Size--
	tree.rebalance(parent, child2)

	return result, isRebalance
}

func sizeRotateType[KEY, VALUE any](cur *Node[KEY, VALUE], child int) bool {
	rchild := ^child + 2
	sub := cur.Children[child]
	if sub == nil {
		return false
	}
	subsub := sub.Children[rchild]
	if subsub == nil {
		return false
	}
	llsize := getSize(sub.Children[child])
	lrsize := getSize(subsub)
	return llsize > lrsize
}

func (tree *Queue[KEY, VALUE]) rebalance(parent *Node[KEY, VALUE], child int) bool {

	node := parent.Children[child]
	lsize, rsize := getSize(node.Children[0]), getSize(node.Children[1])

	h := int(getMaybeHeight(node.Size))
	if h < 2 {
		h = 2
	}
	if h >= len(rootSizeTable) {
		h = len(rootSizeTable) - 1
	}
	bottomsize := rootSizeTable[h].bottomsize

	if lsize > rsize {
		if lsize-rsize >= bottomsize {
			if sizeRotateType(node, 0) {
				rightRotateWithLeft(parent, child)
			} else {
				rightRotate(parent, child)
			}
			return true
		}
	} else if rsize > lsize {
		if rsize-lsize >= bottomsize {
			if sizeRotateType(node, 1) {
				leftRotateWithRight(parent, child)
			} else {
				leftRotate(parent, child)
			}
			return true
		}
	}
	return false
}

func (tree *Queue[KEY, VALUE]) trimLow(cur *Node[KEY, VALUE], key KEY) *Node[KEY, VALUE] {

	if cur == nil {
		return nil
	}

	cmp := tree.Compare(cur.Key, key)
	if cmp == 0 {
		cur.Children[0] = nil
		cur.updateSize()
		return cur
	}

	if cmp < 0 {
		cur = tree.trimLow(cur.Children[1], key)
	} else {
		cur.Children[0] = tree.trimLow(cur.Children[0], key)
	}
	if cur != nil {
		cur.updateSize()
	}
	return cur
}

func (tree *Queue[KEY, VALUE]) trimHigh(cur *Node[KEY, VALUE], key KEY) *Node[KEY, VALUE] {

	if cur == nil {
		return nil
	}

	cmp := tree.Compare(cur.Key, key)
	if cmp == 0 {
		cur.Children[1] = nil
		cur.updateSize()
		return cur
	}

	if cmp > 0 {
		cur = tree.trimHigh(cur.Children[0], key)
	} else {
		cur.Children[1] = tree.trimHigh(cur.Children[1], key)
	}
	if cur != nil {
		cur.updateSize()
	}
	return cur
}

func (tree *Queue[KEY, VALUE]) seekRangeRoot(cur *Node[KEY, VALUE], low, high KEY) *Node[KEY, VALUE] {

	if cur == nil {
		return nil
	}

	cmplow := tree.Compare(cur.Key, low)
	if cmplow == 0 {
		return cur
	}
	cmphigh := tree.Compare(cur.Key, high)
	if cmphigh == 0 {
		return cur
	}

	if cmplow != cmphigh {
		return cur
	}

	dir := 0
	if cmplow < 0 {
		dir = 1
	}

	return tree.seekRangeRoot(cur.Children[dir], low, high)
}

func (tree *Queue[KEY, VALUE]) seekTrimIndexRoot(cur *Node[KEY, VALUE], idx, low, high int) (*Node[KEY, VALUE], int) {

	if idx > low && idx > high {
		cur = cur.Children[0]
		idx -= cur.Children[1].getSize() + 1
		return tree.seekTrimIndexRoot(cur, idx, low, high)
	} else if idx < low && idx < high {
		cur = cur.Children[1]
		idx += cur.Children[0].getSize() + 1
		return tree.seekTrimIndexRoot(cur, idx, low, high)
	}
	return cur, idx
}

func (tree *Queue[KEY, VALUE]) trimIndexLow(parent *Node[KEY, VALUE], child, idx int, low int) *Node[KEY, VALUE] {

	cur := parent.Children[child]
	if cur == nil {
		return nil
	}

	if child == 0 {
		idx -= cur.Children[1].getSize() + 1
	} else {
		idx += cur.Children[0].getSize() + 1
	}

	if idx == low {
		cur.Children[0] = nil
		cur.updateSize()
		return cur
	}

	if idx > low {
		cur.Children[0] = tree.trimIndexLow(cur, 0, idx, low)
	} else {
		cur = tree.trimIndexLow(cur, 1, idx, low)
	}
	if cur != nil {
		cur.updateSize()
	}
	return cur
}

func (tree *Queue[KEY, VALUE]) trimIndexHigh(parent *Node[KEY, VALUE], child, idx int, high int) *Node[KEY, VALUE] {

	cur := parent.Children[child]
	if cur == nil {
		return nil
	}

	if child == 0 {
		idx -= cur.Children[1].getSize() + 1
	} else {
		idx += cur.Children[0].getSize() + 1
	}

	if idx == high {
		cur.Children[1] = nil
		cur.updateSize()
		return cur
	}

	if idx < high {
		cur.Children[1] = tree.trimIndexHigh(cur, 1, idx, high)
	} else {
		cur = tree.trimIndexHigh(cur, 0, idx, high)
	}
	if cur != nil {
		cur.updateSize()
	}
	return cur
}

// 收集低维度节点数据
func (tree *Queue[KEY, VALUE]) removeCollectLows(collect *[]*Node[KEY, VALUE], cur *Node[KEY, VALUE], low KEY) {
	if cur == nil {
		// *collect = append(*collect, cur)
		return
	}

	cmp := tree.Compare(cur.Key, low)
	if cmp == 0 {
		tree.removeCollectLows(collect, cur.Children[0], low)
		return
	}

	if cmp < 0 {
		*collect = append(*collect, cur)
	}

	dir := 0
	if cmp < 0 {
		dir = 1
	}
	tree.removeCollectLows(collect, cur.Children[dir], low)
}

func (tree *Queue[KEY, VALUE]) removeCollectHighs(collect *[]*Node[KEY, VALUE], cur *Node[KEY, VALUE], high KEY) {
	if cur == nil {
		// *collect = append(*collect, cur)
		return
	}

	cmp := tree.Compare(cur.Key, high)
	if cmp == 0 {
		tree.removeCollectHighs(collect, cur.Children[1], high)
		return
	}

	if cmp > 0 {
		*collect = append(*collect, cur)
	}

	dir := 0
	if cmp < 0 {
		dir = 1
	}
	tree.removeCollectHighs(collect, cur.Children[dir], high)
}

// megreThreshold 合并收集的范围节点
func (tree *Queue[KEY, VALUE]) megreThreshold(l []*Node[KEY, VALUE], idx int, t int) *Node[KEY, VALUE] {
	if idx >= len(l) {
		return nil
	}
	cur := l[idx]
	cur.Children[t] = tree.megreThreshold(l, idx+1, t)
	cur.updateSize()
	return cur
}

// leftMegreRight 左边值集合 合并 右值集合
func (tree *Queue[KEY, VALUE]) leftMegreRight(parent *Node[KEY, VALUE], right *Node[KEY, VALUE]) {
	left := parent.Children[1]
	if left.Children[1] == nil {
		left.Children[1] = right
		left.Size += right.Size
		return
	}

	tree.leftMegreRight(left, right)
	left.updateSize()
	tree.rebalance(parent, 1)
}

func (tree *Queue[KEY, VALUE]) removeCollectIndexLows(collect *[]*Node[KEY, VALUE], cur *Node[KEY, VALUE], idx int, low int) {

	if idx < low {
		*collect = append(*collect, cur)
		cur = cur.Children[1]
		if cur == nil {
			return
		}
		tree.removeCollectIndexLows(collect, cur, idx+cur.Children[0].getSize()+1, low)
	} else {
		cur = cur.Children[0]
		if cur == nil {
			return
		}
		tree.removeCollectIndexLows(collect, cur, idx-cur.Children[1].getSize()-1, low)
	}

}

func (tree *Queue[KEY, VALUE]) removeCollectIndexHighs(collect *[]*Node[KEY, VALUE], cur *Node[KEY, VALUE], idx int, high int) {

	if idx > high {
		*collect = append(*collect, cur)
		cur = cur.Children[0]
		if cur == nil {
			return
		}
		tree.removeCollectIndexHighs(collect, cur, idx-cur.Children[1].getSize()-1, high)
	} else {

		cur = cur.Children[1]
		if cur == nil {
			return
		}
		tree.removeCollectIndexHighs(collect, cur, idx+cur.Children[0].getSize()+1, high)
	}

}

func (tree *Queue[KEY, VALUE]) split(left, right *[]*Node[KEY, VALUE], cur *Node[KEY, VALUE], key KEY) {
	if cur == nil {
		return
	}
	cmp := tree.Compare(cur.Key, key)
	if cmp == 0 {
		*left = append(*left, cur)
		tree.split(left, right, cur.Children[1], key)
		return
	}
	if cmp > 0 {
		*right = append(*right, cur)
		tree.split(left, right, cur.Children[0], key)
	} else {
		*left = append(*left, cur)
		tree.split(left, right, cur.Children[1], key)
	}
}

func (tree *Queue[KEY, VALUE]) check() (result string) {
	if errorNode := tree.checkSizeTree(tree.getRoot()); errorNode != nil {
		log.Println(tree.view())
		log.Println(errorNode.view())
		log.Panic("size error")
	}
	return
}

func (tree *Queue[KEY, VALUE]) view() (result string) {
	result = "\n"
	if tree.getRoot() == nil {
		result += "└── nil"
		return
	}
	var nmap = make(map[*Node[KEY, VALUE]]int)
	outputfordebug(nmap, tree.getRoot(), "", true, &result, nil)
	return
}

func (tree *Queue[KEY, VALUE]) viewEx(taregt *Node[KEY, VALUE]) (result string) {
	result = "\n"
	if tree.getRoot() == nil {
		result += "└── nil"
		return
	}
	var nmap = make(map[*Node[KEY, VALUE]]int)
	outputfordebug(nmap, tree.getRoot(), "", true, &result, taregt)
	return
}

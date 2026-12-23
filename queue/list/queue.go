package listqueue

type ListQueue[T any] struct {
	head *Element[T]
	tail *Element[T]

	size int64
}

func New[T any]() *ListQueue[T] {
	return &ListQueue[T]{
		head: nil,
		tail: nil,
		size: 0,
	}
}

// Len returns the number of stored elements as an int. It is the preferred
// cross-package size accessor for new code.
func (lq *ListQueue[T]) Len() int {
	return int(lq.size)
}

// Front returns the value at the front of the deque.
func (lq *ListQueue[T]) Front() (T, bool) {
	var zero T
	if lq.head == nil {
		return zero, false
	}
	return lq.head.value, true
}

// Back returns the value at the back of the deque.
func (lq *ListQueue[T]) Back() (T, bool) {
	var zero T
	if lq.tail == nil {
		return zero, false
	}
	return lq.tail.value, true
}

// FrontElement returns the front node handle, or nil when the deque is empty.
func (lq *ListQueue[T]) FrontElement() *Element[T] { return lq.head }

// BackElement returns the back node handle, or nil when the deque is empty.
func (lq *ListQueue[T]) BackElement() *Element[T] { return lq.tail }

func (lq *ListQueue[T]) PushBack(value T) {
	e := &Element[T]{value: value}
	lq.size++
	if lq.size == 1 {
		lq.head = e
		lq.tail = e
		return
	}

	e.prev = lq.tail
	lq.tail.next = e
	lq.tail = e
}

func (lq *ListQueue[T]) PushFront(value T) {

	e := &Element[T]{value: value}
	lq.size++
	if lq.size == 1 {
		lq.head = e
		lq.tail = e
		return
	}

	e.next = lq.head
	lq.head.prev = e
	lq.head = e

}

func (lq *ListQueue[T]) PopBack() (T, bool) {
	var zero T
	if lq.size == 0 {
		return zero, false
	}

	lq.size--
	if lq.size == 0 {
		p := lq.tail
		lq.head = nil
		lq.tail = nil
		return p.value, true
	}

	p := lq.tail

	prev := p.prev
	prev.next = nil
	p.prev = nil

	lq.tail = prev

	return p.value, true
}

func (lq *ListQueue[T]) PopFront() (T, bool) {
	var zero T
	if lq.size == 0 {
		return zero, false
	}

	lq.size--
	if lq.size == 0 {
		p := lq.head
		lq.head = nil
		lq.tail = nil
		return p.value, true
	}

	p := lq.head

	next := p.next
	next.prev = nil
	p.next = nil

	lq.head = next

	return p.value, true
}

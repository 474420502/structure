# list queue

```go
import "github.com/474420502/structure/queue/list"
```

`queue/list` implements a generic deque backed by a doubly linked list.

## Features

- `PushFront` and `PushBack`
- `PopFront` and `PopBack`
- `Front` and `Back` return endpoint values; `FrontElement` and `BackElement` return node handles
- node handles expose `Prev`, `Next`, and `Value`

## API Snapshot

- `New[T any]() *ListQueue[T]`
- `Len() int`
- `All() iter.Seq[T]`
- `Front() (T, bool)`
- `Back() (T, bool)`
- `FrontElement() *Element[T]`
- `BackElement() *Element[T]`
- `PushFront(value T)`
- `PushBack(value T)`
- `PopFront() (T, bool)`
- `PopBack() (T, bool)`

`Element[T]` provides:

- `Prev() *Element[T]`
- `Next() *Element[T]`
- `Value() T`

## Notes

- This package is useful when you need stable node links at the ends of the queue.
- Like `queue/array`, it works as a deque, not only as a FIFO queue.

## Validation

Behavior is covered by [queue_test.go](./queue_test.go).
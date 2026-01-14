# Queue

## Суть структуры

Queue — FIFO (First In, First Out) структура данных.

```go
// Простая реализация на slice (неэффективная для больших данных)
type Queue []int

func (q *Queue) Enqueue(v int) { *q = append(*q, v) }
func (q *Queue) Dequeue() int  { v := (*q)[0]; *q = (*q)[1:]; return v }
func (q *Queue) Front() int    { return (*q)[0] }
func (q *Queue) Empty() bool   { return len(*q) == 0 }
```

## Варианты реализации

1. **Slice** — простой, но Dequeue O(n)
2. **Ring buffer** — O(1) все операции
3. **Linked list** — O(1) все операции
4. **container/list** — стандартная библиотека

## Сложность операций

| Операция | Slice | Ring/List |
|----------|-------|-----------|
| Enqueue | O(1)* | O(1) |
| Dequeue | O(n) | O(1) |
| Front | O(1) | O(1) |
| IsEmpty | O(1) | O(1) |

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Implement Queue using Stacks](./queue_using_stacks.go) | Easy |
| 2 | [Number of Recent Calls](./recent_calls.go) | Easy |
| 3 | [Design Circular Queue](./circular_queue.go) | Medium |
| 4 | [Sliding Window Maximum](./sliding_window_max.go) | Hard |

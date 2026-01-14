# Heap (Priority Queue)

## Суть структуры

Heap — полное бинарное дерево, где родитель всегда больше (max-heap) или меньше (min-heap) детей.

```go
// В Go используем container/heap
import "container/heap"

type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // min-heap
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *IntHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *IntHeap) Pop() any          { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }
```

## Свойства

- **Индексация**: parent = (i-1)/2, left = 2i+1, right = 2i+2
- **Высота**: O(log n)
- **Heapify**: O(n) для построения из массива

## Сложность операций

| Операция | Сложность |
|----------|-----------|
| Insert (Push) | O(log n) |
| Extract (Pop) | O(log n) |
| Peek (Top) | O(1) |
| Heapify | O(n) |

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Kth Largest Element](./kth_largest.go) | Medium |
| 2 | [Merge K Sorted Lists](./merge_k_lists.go) | Hard |
| 3 | [Find Median from Data Stream](./median_finder.go) | Hard |
| 4 | [Task Scheduler](./task_scheduler.go) | Medium |
| 5 | [Top K Frequent Words](./top_k_words.go) | Medium |

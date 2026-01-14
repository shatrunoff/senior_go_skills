# Segment Tree

## Суть структуры

Segment Tree — дерево для эффективных range queries и point updates.

```go
type SegmentTree struct {
    tree []int
    n    int
}
```

## Применение

- Range sum/min/max queries
- Range updates
- Counting inversions

## Сложность операций

| Операция | Сложность |
|----------|-----------|
| Build | O(n) |
| Query | O(log n) |
| Update | O(log n) |
| Space | O(n) |

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Range Sum Query - Mutable](./range_sum.go) | Medium |
| 2 | [Count of Smaller Numbers After Self](./count_smaller.go) | Hard |

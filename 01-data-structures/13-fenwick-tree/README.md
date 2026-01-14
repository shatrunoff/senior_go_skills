# Fenwick Tree (Binary Indexed Tree)

## Суть структуры

Fenwick Tree — компактная структура для prefix sum queries и point updates.

```go
type BIT struct {
    tree []int
}

func (b *BIT) Update(i, delta int) {
    for ; i < len(b.tree); i += i & (-i) {
        b.tree[i] += delta
    }
}

func (b *BIT) Query(i int) int {
    sum := 0
    for ; i > 0; i -= i & (-i) {
        sum += b.tree[i]
    }
    return sum
}
```

## Преимущества над Segment Tree

- Меньше памяти (n vs 2n)
- Проще реализация
- Быстрее на практике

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
| 2 | [Count of Range Sum](./count_range_sum.go) | Hard |

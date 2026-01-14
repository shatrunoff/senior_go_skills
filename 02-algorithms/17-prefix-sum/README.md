# Prefix Sum

## Суть техники

Предвычисление кумулятивных сумм для O(1) range queries.

```go
// Построение prefix sum
prefix := make([]int, len(nums)+1)
for i, n := range nums {
    prefix[i+1] = prefix[i] + n
}

// Query: sum(l, r) = prefix[r+1] - prefix[l]
```

## Варианты

1. **1D Prefix Sum** — сумма на отрезке
2. **2D Prefix Sum** — сумма в прямоугольнике
3. **Prefix XOR** — XOR на отрезке
4. **Prefix + HashMap** — подсчёт подмассивов с заданной суммой

## Сложность

- Build: O(n)
- Query: O(1)
- Space: O(n)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Range Sum Query - Immutable](./prefix_sum.go) | Easy |
| 2 | [Subarray Sum Equals K](./prefix_sum.go) | Medium |
| 3 | [Range Sum Query 2D](./prefix_sum_2d.go) | Medium |
| 4 | [Contiguous Array](./contiguous_array.go) | Medium |

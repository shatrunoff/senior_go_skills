# Quick Sort

## Суть алгоритма

Divide and Conquer: выбираем pivot, разделяем на меньшие и большие, сортируем рекурсивно.

```go
func quickSort(nums []int, lo, hi int) {
    if lo >= hi {
        return
    }
    pivot := partition(nums, lo, hi)
    quickSort(nums, lo, pivot-1)
    quickSort(nums, pivot+1, hi)
}
```

## Свойства

- **Нестабильная** — может менять порядок равных элементов
- **In-place** — O(1) дополнительной памяти (не считая стека)
- **Быстрая на практике** — хорошая cache locality

## Сложность

- Time: O(n log n) average, O(n²) worst
- Space: O(log n) для стека

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Sort an Array](./sort_array.go) | Medium |
| 2 | [Sort Colors](./sort_colors.go) | Medium |

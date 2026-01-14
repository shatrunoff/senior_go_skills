# Merge Sort

## Суть алгоритма

Divide and Conquer: делим массив пополам, сортируем рекурсивно, сливаем.

```go
func mergeSort(nums []int) []int {
    if len(nums) <= 1 {
        return nums
    }
    mid := len(nums) / 2
    left := mergeSort(nums[:mid])
    right := mergeSort(nums[mid:])
    return merge(left, right)
}
```

## Свойства

- **Стабильная** — сохраняет порядок равных элементов
- **Not in-place** — требует O(n) дополнительной памяти
- **Предсказуемая** — всегда O(n log n)

## Сложность

- Time: O(n log n) — всегда
- Space: O(n)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Sort an Array](./sort_array.go) | Medium |
| 2 | [Sort List](./sort_list.go) | Medium |
| 3 | [Count of Smaller Numbers After Self](./count_smaller.go) | Hard |

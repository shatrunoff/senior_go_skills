# Binary Search

## Суть алгоритма

Поиск в отсортированном массиве за O(log n) путём деления пополам.

```go
func binarySearch(nums []int, target int) int {
    lo, hi := 0, len(nums)-1
    for lo <= hi {
        mid := lo + (hi-lo)/2
        if nums[mid] == target {
            return mid
        } else if nums[mid] < target {
            lo = mid + 1
        } else {
            hi = mid - 1
        }
    }
    return -1
}
```

## Варианты

1. **Exact match** — найти элемент
2. **Lower bound** — первый >= target
3. **Upper bound** — первый > target
4. **Search on answer** — бинпоиск по ответу

## Сложность

- Time: O(log n)
- Space: O(1)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Binary Search](./binary_search.go) | Easy |
| 2 | [Search in Rotated Sorted Array](./search_rotated.go) | Medium |
| 3 | [Find Minimum in Rotated Sorted Array](./find_min_rotated.go) | Medium |
| 4 | [Search a 2D Matrix](./search_matrix.go) | Medium |
| 5 | [Koko Eating Bananas](./koko_bananas.go) | Medium |

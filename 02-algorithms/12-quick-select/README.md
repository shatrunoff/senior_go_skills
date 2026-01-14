# Quick Select

## Суть алгоритма

Поиск k-го элемента за O(n) average используя partition из Quick Sort.

```go
func quickSelect(nums []int, k int) int {
    lo, hi := 0, len(nums)-1
    k = len(nums) - k  // для k-th largest
    
    for lo < hi {
        pivot := partition(nums, lo, hi)
        if pivot == k {
            return nums[k]
        } else if pivot < k {
            lo = pivot + 1
        } else {
            hi = pivot - 1
        }
    }
    return nums[k]
}
```

## Сложность

- Time: O(n) average, O(n²) worst
- Space: O(1)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Kth Largest Element](./kth_largest.go) | Medium |

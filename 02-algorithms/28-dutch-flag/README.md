# Dutch National Flag

## Суть алгоритма

3-way partition за один проход. Разделение массива на три части: меньше pivot, равно pivot, больше pivot.

```go
func dutchFlag(nums []int, pivot int) {
    lo, mid, hi := 0, 0, len(nums)-1
    
    for mid <= hi {
        if nums[mid] < pivot {
            nums[lo], nums[mid] = nums[mid], nums[lo]
            lo++
            mid++
        } else if nums[mid] > pivot {
            nums[mid], nums[hi] = nums[hi], nums[mid]
            hi--
        } else {
            mid++
        }
    }
}
```

## Инварианты

- [0, lo): элементы < pivot
- [lo, mid): элементы == pivot
- [mid, hi]: неизвестно
- (hi, n): элементы > pivot

## Применение

- Sort Colors (0, 1, 2)
- 3-way quicksort
- Разделение по условию

## Сложность

- Time: O(n)
- Space: O(1)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Sort Colors](./dutch_flag.go) | Medium |
| 2 | [Move Zeroes](./move_zeroes.go) | Easy |

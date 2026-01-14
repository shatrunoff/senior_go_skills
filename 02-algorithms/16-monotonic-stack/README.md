# Monotonic Stack

## Суть структуры

Стек, в котором элементы всегда упорядочены (возрастают или убывают).

```go
// Monotonic decreasing stack для next greater element
func nextGreater(nums []int) []int {
    n := len(nums)
    res := make([]int, n)
    stack := []int{} // индексы
    
    for i := 0; i < n; i++ {
        for len(stack) > 0 && nums[i] > nums[stack[len(stack)-1]] {
            j := stack[len(stack)-1]
            stack = stack[:len(stack)-1]
            res[j] = nums[i]
        }
        stack = append(stack, i)
    }
    return res
}
```

## Паттерны

1. **Next Greater Element** — decreasing stack
2. **Next Smaller Element** — increasing stack
3. **Previous Greater/Smaller** — итерируем справа налево
4. **Histogram problems** — площадь прямоугольника

## Сложность

- Time: O(n) — каждый элемент push/pop один раз
- Space: O(n)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Next Greater Element I](./monotonic.go) | Easy |
| 2 | [Daily Temperatures](./monotonic.go) | Medium |
| 3 | [Largest Rectangle in Histogram](./largest_rectangle.go) | Hard |
| 4 | [Trapping Rain Water](./trapping_rain.go) | Hard |

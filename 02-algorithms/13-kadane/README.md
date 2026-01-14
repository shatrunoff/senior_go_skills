# Kadane's Algorithm

## Суть алгоритма

Поиск максимальной суммы непрерывного подмассива за один проход.

```go
func kadane(nums []int) int {
    maxSum, curSum := nums[0], nums[0]
    for i := 1; i < len(nums); i++ {
        curSum = max(nums[i], curSum + nums[i])
        maxSum = max(maxSum, curSum)
    }
    return maxSum
}
```

## Идея

На каждом шаге решаем: начать новый подмассив с текущего элемента или продолжить предыдущий.

## Варианты

1. **Classic** — максимальная сумма
2. **Circular** — массив замкнут в кольцо
3. **With indices** — вернуть границы подмассива
4. **Min subarray** — инвертируем знаки

## Сложность

- Time: O(n)
- Space: O(1)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Maximum Subarray](./kadane.go) | Medium |
| 2 | [Maximum Sum Circular Subarray](./kadane.go) | Medium |
| 3 | [Maximum Product Subarray](./max_product.go) | Medium |

# Boyer-Moore Voting Algorithm

## Суть алгоритма

Поиск majority element (элемент, встречающийся > n/2 раз) за O(n) time и O(1) space.

```go
func majorityElement(nums []int) int {
    candidate := nums[0]
    count := 1
    
    for i := 1; i < len(nums); i++ {
        if count == 0 {
            candidate = nums[i]
            count = 1
        } else if nums[i] == candidate {
            count++
        } else {
            count--
        }
    }
    return candidate
}
```

## Идея

- Если элемент — majority, он "переживёт" все отмены
- Каждая пара (majority, non-majority) взаимно уничтожается
- В конце останется majority

## Обобщение

Для элементов > n/k: используем k-1 кандидатов

## Сложность

- Time: O(n)
- Space: O(1)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Majority Element](./boyer_moore.go) | Easy |
| 2 | [Majority Element II](./boyer_moore.go) | Medium |

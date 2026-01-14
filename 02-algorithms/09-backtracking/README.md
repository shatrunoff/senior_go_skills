# Backtracking

## Суть техники

Систематический перебор всех возможных решений с отсечением неперспективных ветвей.

```go
func backtrack(path []int, choices []int) {
    if isComplete(path) {
        result = append(result, copy(path))
        return
    }
    
    for _, choice := range choices {
        if isValid(choice) {
            path = append(path, choice)
            backtrack(path, choices)
            path = path[:len(path)-1]  // откат
        }
    }
}
```

## Применение

- Генерация перестановок/комбинаций
- Решение судоку
- N-Queens
- Поиск путей

## Сложность

Обычно экспоненциальная: O(n!) или O(2^n)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Subsets](./subsets.go) | Medium |
| 2 | [Permutations](./permutations.go) | Medium |
| 3 | [Combination Sum](./combination_sum.go) | Medium |
| 4 | [N-Queens](./n_queens.go) | Hard |
| 5 | [Palindrome Partitioning](./palindrome_partition.go) | Medium |

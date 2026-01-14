# Divide and Conquer

## Суть техники

1. **Divide** — разбить задачу на подзадачи
2. **Conquer** — решить подзадачи рекурсивно
3. **Combine** — объединить решения

```go
func divideConquer(problem) solution {
    if isBaseCase(problem) {
        return baseSolution(problem)
    }
    
    left, right := split(problem)
    leftSol := divideConquer(left)
    rightSol := divideConquer(right)
    
    return combine(leftSol, rightSol)
}
```

## Примеры

1. **Merge Sort** — сортировка слиянием
2. **Quick Sort** — быстрая сортировка
3. **Binary Search** — бинарный поиск
4. **Closest Pair** — ближайшая пара точек

## Сложность

Master theorem: T(n) = aT(n/b) + f(n)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Maximum Subarray](./divide_conquer.go) | Medium |
| 2 | [Majority Element](./divide_conquer.go) | Easy |
| 3 | [Pow(x, n)](./pow.go) | Medium |
| 4 | [Search a 2D Matrix II](./search_matrix.go) | Medium |

# Union-Find (Disjoint Set)

## Суть структуры

Union-Find — структура для отслеживания множеств непересекающихся элементов.

```go
type UnionFind struct {
    parent []int
    rank   []int
}

func NewUnionFind(n int) *UnionFind {
    parent := make([]int, n)
    rank := make([]int, n)
    for i := range parent {
        parent[i] = i
    }
    return &UnionFind{parent, rank}
}
```

## Оптимизации

1. **Path compression** — сжатие пути при Find
2. **Union by rank** — присоединяем меньшее дерево к большему

## Сложность операций

| Операция | Без оптимизаций | С оптимизациями |
|----------|-----------------|-----------------|
| Find | O(n) | O(α(n)) ≈ O(1) |
| Union | O(n) | O(α(n)) ≈ O(1) |

α(n) — обратная функция Аккермана, практически константа

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Number of Connected Components](./connected_components.go) | Medium |
| 2 | [Redundant Connection](./redundant_connection.go) | Medium |
| 3 | [Accounts Merge](./accounts_merge.go) | Medium |

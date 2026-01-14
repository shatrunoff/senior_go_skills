# DFS (Depth-First Search)

## Суть алгоритма

Обход графа/дерева "в глубину" — идём как можно дальше, потом возвращаемся.

```go
// Рекурсивный DFS
func dfs(node *TreeNode) {
    if node == nil {
        return
    }
    // process node
    dfs(node.Left)
    dfs(node.Right)
}

// Итеративный DFS (со стеком)
func dfsIterative(root *TreeNode) {
    stack := []*TreeNode{root}
    for len(stack) > 0 {
        node := stack[len(stack)-1]
        stack = stack[:len(stack)-1]
        // process node
        if node.Right != nil {
            stack = append(stack, node.Right)
        }
        if node.Left != nil {
            stack = append(stack, node.Left)
        }
    }
}
```

## Применение

- Обход деревьев и графов
- Поиск пути
- Топологическая сортировка
- Поиск компонент связности
- Backtracking

## Сложность

- Time: O(V + E)
- Space: O(V) — для стека вызовов

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Path Sum](./path_sum.go) | Easy |
| 2 | [Number of Islands](./num_islands.go) | Medium |
| 3 | [Max Area of Island](./max_area_island.go) | Medium |
| 4 | [Word Search](./word_search.go) | Medium |

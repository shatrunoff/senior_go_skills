# BFS (Breadth-First Search)

## Суть алгоритма

Обход графа/дерева "в ширину" — сначала все соседи, потом соседи соседей.

```go
func bfs(root *TreeNode) {
    queue := []*TreeNode{root}
    for len(queue) > 0 {
        node := queue[0]
        queue = queue[1:]
        // process node
        if node.Left != nil {
            queue = append(queue, node.Left)
        }
        if node.Right != nil {
            queue = append(queue, node.Right)
        }
    }
}
```

## Применение

- Кратчайший путь в невзвешенном графе
- Level order traversal
- Поиск ближайшего элемента
- Multi-source BFS

## Сложность

- Time: O(V + E)
- Space: O(V)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Binary Tree Level Order Traversal](./level_order.go) | Medium |
| 2 | [Rotting Oranges](./rotting_oranges.go) | Medium |
| 3 | [Walls and Gates](./walls_gates.go) | Medium |
| 4 | [Word Ladder](./word_ladder.go) | Hard |

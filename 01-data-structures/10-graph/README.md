# Graph

## Суть структуры

Граф — множество вершин (nodes) и рёбер (edges).

## Представления

```go
// 1. Adjacency List (самый частый)
graph := make(map[int][]int)
graph[0] = []int{1, 2}

// 2. Adjacency Matrix
matrix := make([][]int, n)
matrix[i][j] = 1 // есть ребро

// 3. Edge List
edges := [][]int{{0, 1}, {1, 2}}
```

## Типы графов

- **Directed / Undirected**
- **Weighted / Unweighted**
- **Cyclic / Acyclic (DAG)**
- **Connected / Disconnected**

## Основные алгоритмы

| Алгоритм | Применение | Сложность |
|----------|------------|-----------|
| BFS | Кратчайший путь (unweighted) | O(V+E) |
| DFS | Обход, поиск цикла | O(V+E) |
| Dijkstra | Кратчайший путь (weighted) | O((V+E)logV) |
| Topological Sort | Порядок зависимостей | O(V+E) |
| Union-Find | Компоненты связности | O(α(n)) |

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Number of Islands](./num_islands.go) | Medium |
| 2 | [Clone Graph](./clone_graph.go) | Medium |
| 3 | [Course Schedule](./course_schedule.go) | Medium |
| 4 | [Pacific Atlantic Water Flow](./pacific_atlantic.go) | Medium |

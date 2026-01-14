# Tarjan's Algorithm

## Суть алгоритма

Поиск Strongly Connected Components (SCC) и мостов/точек сочленения за один DFS.

```go
func tarjan(node int) {
    disc[node] = time
    low[node] = time
    time++
    stack = append(stack, node)
    onStack[node] = true
    
    for _, neighbor := range graph[node] {
        if disc[neighbor] == -1 {
            tarjan(neighbor)
            low[node] = min(low[node], low[neighbor])
        } else if onStack[neighbor] {
            low[node] = min(low[node], disc[neighbor])
        }
    }
    
    // Если node — корень SCC
    if low[node] == disc[node] {
        // pop stack until node
    }
}
```

## Понятия

- **disc[v]** — время обнаружения вершины
- **low[v]** — минимальный disc достижимый из поддерева v
- **Bridge** — ребро (u,v) где low[v] > disc[u]
- **Articulation point** — вершина, удаление которой увеличивает число компонент

## Сложность

- Time: O(V + E)
- Space: O(V)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Critical Connections in a Network](./tarjan.go) | Hard |

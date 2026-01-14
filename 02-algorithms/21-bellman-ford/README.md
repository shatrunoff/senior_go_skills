# Bellman-Ford Algorithm

## Суть алгоритма

Поиск кратчайших путей от одной вершины до всех остальных. Работает с отрицательными весами и детектирует отрицательные циклы.

```go
func bellmanFord(n int, edges [][]int, src int) []int {
    dist := make([]int, n)
    for i := range dist {
        dist[i] = INF
    }
    dist[src] = 0
    
    // Relax all edges V-1 times
    for i := 0; i < n-1; i++ {
        for _, e := range edges {
            u, v, w := e[0], e[1], e[2]
            if dist[u] != INF && dist[u]+w < dist[v] {
                dist[v] = dist[u] + w
            }
        }
    }
    
    // Check for negative cycle
    for _, e := range edges {
        if dist[e[0]] != INF && dist[e[0]]+e[2] < dist[e[1]] {
            return nil // negative cycle
        }
    }
    return dist
}
```

## Сравнение с Dijkstra

| | Bellman-Ford | Dijkstra |
|---|---|---|
| Negative weights | ✓ | ✗ |
| Negative cycles | Detects | ✗ |
| Time | O(VE) | O((V+E)logV) |

## Сложность

- Time: O(V * E)
- Space: O(V)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Cheapest Flights Within K Stops](./bellman_ford.go) | Medium |
| 2 | [Network Delay Time](./network_delay.go) | Medium |

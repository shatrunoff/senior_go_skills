# Dijkstra's Algorithm

## Суть алгоритма

Поиск кратчайшего пути от одной вершины до всех остальных во взвешенном графе с неотрицательными весами.

```go
func dijkstra(n int, edges [][]int, src int) []int {
    graph := make([][]pair, n)
    for _, e := range edges {
        graph[e[0]] = append(graph[e[0]], pair{e[1], e[2]})
    }
    
    dist := make([]int, n)
    for i := range dist {
        dist[i] = math.MaxInt
    }
    dist[src] = 0
    
    pq := &MinHeap{{0, src}}
    
    for pq.Len() > 0 {
        cur := heap.Pop(pq).(pair)
        if cur.dist > dist[cur.node] {
            continue
        }
        for _, next := range graph[cur.node] {
            newDist := dist[cur.node] + next.dist
            if newDist < dist[next.node] {
                dist[next.node] = newDist
                heap.Push(pq, pair{newDist, next.node})
            }
        }
    }
    return dist
}
```

## Сложность

- Time: O((V + E) log V)
- Space: O(V + E)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Network Delay Time](./network_delay.go) | Medium |
| 2 | [Path with Minimum Effort](./min_effort.go) | Medium |
| 3 | [Cheapest Flights Within K Stops](./cheapest_flights.go) | Medium |

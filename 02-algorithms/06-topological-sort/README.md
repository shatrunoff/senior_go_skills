# Topological Sort

## Суть алгоритма

Линейное упорядочивание вершин DAG (направленного ациклического графа), где для каждого ребра u→v вершина u идёт перед v.

## Два подхода

1. **Kahn's Algorithm (BFS)** — используем indegree
2. **DFS** — постпорядок + реверс

```go
// Kahn's Algorithm
func topoSort(n int, edges [][]int) []int {
    indegree := make([]int, n)
    graph := make([][]int, n)
    for _, e := range edges {
        graph[e[0]] = append(graph[e[0]], e[1])
        indegree[e[1]]++
    }
    
    queue := []int{}
    for i, d := range indegree {
        if d == 0 {
            queue = append(queue, i)
        }
    }
    
    var order []int
    for len(queue) > 0 {
        node := queue[0]
        queue = queue[1:]
        order = append(order, node)
        for _, next := range graph[node] {
            indegree[next]--
            if indegree[next] == 0 {
                queue = append(queue, next)
            }
        }
    }
    return order
}
```

## Сложность

- Time: O(V + E)
- Space: O(V + E)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Course Schedule](./course_schedule.go) | Medium |
| 2 | [Course Schedule II](./course_schedule_ii.go) | Medium |
| 3 | [Alien Dictionary](./alien_dictionary.go) | Hard |

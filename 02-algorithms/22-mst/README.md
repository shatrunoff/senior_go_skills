# Minimum Spanning Tree (MST)

## Суть задачи

Найти подмножество рёбер, соединяющее все вершины с минимальным суммарным весом.

## Алгоритмы

### Kruskal (Union-Find)
```go
// Сортируем рёбра по весу, добавляем если не создаёт цикл
sort.Slice(edges, func(i, j int) bool {
    return edges[i][2] < edges[j][2]
})
for _, e := range edges {
    if uf.Union(e[0], e[1]) {
        cost += e[2]
    }
}
```

### Prim (Heap)
```go
// Начинаем с любой вершины, добавляем минимальное ребро к непосещённой
pq.Push(Edge{0, start})
for pq.Len() > 0 {
    e := pq.Pop()
    if visited[e.node] { continue }
    visited[e.node] = true
    cost += e.weight
    // добавляем соседей в heap
}
```

## Сравнение

| | Kruskal | Prim |
|---|---|---|
| Best for | Sparse graphs | Dense graphs |
| Time | O(E log E) | O(E log V) |
| Data structure | Union-Find | Heap |

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Min Cost to Connect All Points](./mst.go) | Medium |
| 2 | [Connecting Cities With Minimum Cost](./connecting_cities.go) | Medium |

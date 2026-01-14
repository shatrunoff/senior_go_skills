package mst

import (
	"container/heap"
	"sort"
)

// Kruskal's Algorithm with Union-Find
// Time: O(E log E), Space: O(V)

type UnionFind struct {
	parent, rank []int
}

func NewUF(n int) *UnionFind {
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	return &UnionFind{parent, make([]int, n)}
}

func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *UnionFind) Union(x, y int) bool {
	px, py := uf.Find(x), uf.Find(y)
	if px == py {
		return false
	}
	if uf.rank[px] < uf.rank[py] {
		px, py = py, px
	}
	uf.parent[py] = px
	if uf.rank[px] == uf.rank[py] {
		uf.rank[px]++
	}
	return true
}

func kruskal(n int, edges [][]int) int {
	sort.Slice(edges, func(i, j int) bool {
		return edges[i][2] < edges[j][2]
	})

	uf := NewUF(n)
	cost := 0
	edgeCount := 0

	for _, e := range edges {
		if uf.Union(e[0], e[1]) {
			cost += e[2]
			edgeCount++
			if edgeCount == n-1 {
				break
			}
		}
	}
	return cost
}

// Prim's Algorithm with Heap
// Time: O(E log V), Space: O(V)

type Edge struct {
	cost, node int
}
type EdgeHeap []Edge

func (h EdgeHeap) Len() int           { return len(h) }
func (h EdgeHeap) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h EdgeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *EdgeHeap) Push(x any)        { *h = append(*h, x.(Edge)) }
func (h *EdgeHeap) Pop() any          { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }

func prim(n int, edges [][]int) int {
	graph := make([][]Edge, n)
	for _, e := range edges {
		graph[e[0]] = append(graph[e[0]], Edge{e[2], e[1]})
		graph[e[1]] = append(graph[e[1]], Edge{e[2], e[0]})
	}

	visited := make([]bool, n)
	pq := &EdgeHeap{{0, 0}}
	heap.Init(pq)
	cost := 0

	for pq.Len() > 0 {
		e := heap.Pop(pq).(Edge)
		if visited[e.node] {
			continue
		}
		visited[e.node] = true
		cost += e.cost

		for _, next := range graph[e.node] {
			if !visited[next.node] {
				heap.Push(pq, next)
			}
		}
	}
	return cost
}

// LeetCode 1584: Min Cost to Connect All Points
func minCostConnectPoints(points [][]int) int {
	n := len(points)
	edges := make([][]int, 0)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dist := abs(points[i][0]-points[j][0]) + abs(points[i][1]-points[j][1])
			edges = append(edges, []int{i, j, dist})
		}
	}

	return kruskal(n, edges)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

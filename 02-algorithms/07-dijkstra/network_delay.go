package dijkstra

import (
	"container/heap"
	"math"
)

type pair struct {
	dist, node int
}

type MinHeap []pair

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x any)        { *h = append(*h, x.(pair)) }
func (h *MinHeap) Pop() any          { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }

// LeetCode 743: Network Delay Time
// Time: O((V+E) log V), Space: O(V+E)

func networkDelayTime(times [][]int, n int, k int) int {
	graph := make([][]pair, n+1)
	for _, t := range times {
		graph[t[0]] = append(graph[t[0]], pair{t[2], t[1]})
	}

	dist := make([]int, n+1)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[k] = 0

	pq := &MinHeap{{0, k}}
	heap.Init(pq)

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

	maxDist := 0
	for i := 1; i <= n; i++ {
		if dist[i] == math.MaxInt {
			return -1
		}
		maxDist = max(maxDist, dist[i])
	}
	return maxDist
}

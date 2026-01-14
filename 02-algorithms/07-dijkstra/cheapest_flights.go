package dijkstra

import (
	"container/heap"
	"math"
)

// LeetCode 787: Cheapest Flights Within K Stops
// Modified Dijkstra с ограничением на количество остановок
// Time: O(E * K log(E * K)), Space: O(V * K)

type flight struct {
	cost, city, stops int
}

type FlightHeap []flight

func (h FlightHeap) Len() int           { return len(h) }
func (h FlightHeap) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h FlightHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *FlightHeap) Push(x any)        { *h = append(*h, x.(flight)) }
func (h *FlightHeap) Pop() any          { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }

func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
	graph := make([][]pair, n)
	for _, f := range flights {
		graph[f[0]] = append(graph[f[0]], pair{f[2], f[1]})
	}

	// dist[city] = минимальное количество остановок чтобы добраться
	stops := make([]int, n)
	for i := range stops {
		stops[i] = math.MaxInt
	}

	pq := &FlightHeap{{0, src, 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(flight)

		if cur.city == dst {
			return cur.cost
		}

		if cur.stops > k || cur.stops >= stops[cur.city] {
			continue
		}
		stops[cur.city] = cur.stops

		for _, next := range graph[cur.city] {
			heap.Push(pq, flight{cur.cost + next.dist, next.node, cur.stops + 1})
		}
	}
	return -1
}

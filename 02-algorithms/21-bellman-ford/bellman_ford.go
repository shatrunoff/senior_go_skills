package bellmanford

import "math"

// Bellman-Ford Algorithm
// Time: O(V*E), Space: O(V)

func bellmanFord(n int, edges [][]int, src int) ([]int, bool) {
	dist := make([]int, n)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[src] = 0

	// Relax all edges V-1 times
	for i := 0; i < n-1; i++ {
		for _, e := range edges {
			u, v, w := e[0], e[1], e[2]
			if dist[u] != math.MaxInt && dist[u]+w < dist[v] {
				dist[v] = dist[u] + w
			}
		}
	}

	// Check for negative cycle
	for _, e := range edges {
		u, v, w := e[0], e[1], e[2]
		if dist[u] != math.MaxInt && dist[u]+w < dist[v] {
			return nil, true // negative cycle
		}
	}

	return dist, false
}

// LeetCode 787: Cheapest Flights Within K Stops (Bellman-Ford variant)
func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
	dist := make([]int, n)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[src] = 0

	for i := 0; i <= k; i++ {
		temp := make([]int, n)
		copy(temp, dist)
		for _, f := range flights {
			u, v, w := f[0], f[1], f[2]
			if dist[u] != math.MaxInt && dist[u]+w < temp[v] {
				temp[v] = dist[u] + w
			}
		}
		dist = temp
	}

	if dist[dst] == math.MaxInt {
		return -1
	}
	return dist[dst]
}

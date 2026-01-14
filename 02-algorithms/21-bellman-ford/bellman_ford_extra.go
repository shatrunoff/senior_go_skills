package bellmanford

import "math"

// LeetCode 743: Network Delay Time (Bellman-Ford version)
// Time: O(V*E), Space: O(V)

func networkDelayTime(times [][]int, n int, k int) int {
	dist := make([]int, n+1)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[k] = 0

	for i := 0; i < n-1; i++ {
		updated := false
		for _, t := range times {
			u, v, w := t[0], t[1], t[2]
			if dist[u] != math.MaxInt && dist[u]+w < dist[v] {
				dist[v] = dist[u] + w
				updated = true
			}
		}
		if !updated {
			break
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

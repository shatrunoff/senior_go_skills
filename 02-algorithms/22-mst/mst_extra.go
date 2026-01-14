package mst

// LeetCode 1135: Connecting Cities With Minimum Cost
// Time: O(E log E), Space: O(V)

func minimumCost(n int, connections [][]int) int {
	edges := make([][]int, len(connections))
	for i, c := range connections {
		edges[i] = []int{c[0] - 1, c[1] - 1, c[2]}
	}

	cost := kruskal(n, edges)

	// Проверяем связность
	uf := NewUF(n)
	for _, e := range edges {
		uf.Union(e[0], e[1])
	}

	components := 0
	for i := 0; i < n; i++ {
		if uf.Find(i) == i {
			components++
		}
	}

	if components > 1 {
		return -1
	}
	return cost
}

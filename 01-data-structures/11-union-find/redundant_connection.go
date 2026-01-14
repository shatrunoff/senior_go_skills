package unionfind

// LeetCode 684: Redundant Connection
// Найти ребро, которое создаёт цикл
// Time: O(n * α(n)), Space: O(n)

func findRedundantConnection(edges [][]int) []int {
	n := len(edges)
	uf := NewUnionFind(n + 1)

	for _, e := range edges {
		if !uf.Union(e[0], e[1]) {
			return e
		}
	}
	return nil
}

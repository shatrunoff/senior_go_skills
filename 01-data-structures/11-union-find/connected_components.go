package unionfind

// LeetCode 323: Number of Connected Components in an Undirected Graph
// Time: O(E * α(V)), Space: O(V)

func countComponents(n int, edges [][]int) int {
	uf := NewUnionFind(n)
	for _, e := range edges {
		uf.Union(e[0], e[1])
	}
	return uf.Count()
}

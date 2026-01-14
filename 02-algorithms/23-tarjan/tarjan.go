package tarjan

// LeetCode 1192: Critical Connections in a Network
// Tarjan's algorithm for finding bridges
// Time: O(V+E), Space: O(V+E)

func criticalConnections(n int, connections [][]int) [][]int {
	graph := make([][]int, n)
	for _, c := range connections {
		graph[c[0]] = append(graph[c[0]], c[1])
		graph[c[1]] = append(graph[c[1]], c[0])
	}

	disc := make([]int, n)
	low := make([]int, n)
	for i := range disc {
		disc[i] = -1
	}

	var bridges [][]int
	time := 0

	var dfs func(node, parent int)
	dfs = func(node, parent int) {
		disc[node] = time
		low[node] = time
		time++

		for _, neighbor := range graph[node] {
			if neighbor == parent {
				continue
			}
			if disc[neighbor] == -1 {
				dfs(neighbor, node)
				low[node] = min(low[node], low[neighbor])
				if low[neighbor] > disc[node] {
					bridges = append(bridges, []int{node, neighbor})
				}
			} else {
				low[node] = min(low[node], disc[neighbor])
			}
		}
	}

	for i := 0; i < n; i++ {
		if disc[i] == -1 {
			dfs(i, -1)
		}
	}

	return bridges
}

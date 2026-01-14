package toposort

// LeetCode 210: Course Schedule II
// Time: O(V+E), Space: O(V+E)

func findOrder(numCourses int, prerequisites [][]int) []int {
	indegree := make([]int, numCourses)
	graph := make([][]int, numCourses)

	for _, p := range prerequisites {
		graph[p[1]] = append(graph[p[1]], p[0])
		indegree[p[0]]++
	}

	queue := []int{}
	for i, d := range indegree {
		if d == 0 {
			queue = append(queue, i)
		}
	}

	order := make([]int, 0, numCourses)
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		order = append(order, node)

		for _, next := range graph[node] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(order) != numCourses {
		return nil
	}
	return order
}

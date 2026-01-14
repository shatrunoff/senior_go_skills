package graph

// LeetCode 207: Course Schedule
// Topological sort / Cycle detection
// Time: O(V+E), Space: O(V+E)

func canFinish(numCourses int, prerequisites [][]int) bool {
	graph := make([][]int, numCourses)
	for _, p := range prerequisites {
		graph[p[1]] = append(graph[p[1]], p[0])
	}

	// 0 = unvisited, 1 = visiting, 2 = visited
	state := make([]int, numCourses)

	var hasCycle func(int) bool
	hasCycle = func(course int) bool {
		if state[course] == 1 {
			return true // cycle
		}
		if state[course] == 2 {
			return false
		}

		state[course] = 1
		for _, next := range graph[course] {
			if hasCycle(next) {
				return true
			}
		}
		state[course] = 2
		return false
	}

	for i := 0; i < numCourses; i++ {
		if hasCycle(i) {
			return false
		}
	}
	return true
}

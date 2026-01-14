package bfs

import "math"

// LeetCode 286: Walls and Gates
// Multi-source BFS from gates
// Time: O(m*n), Space: O(m*n)

const INF = math.MaxInt32

func wallsAndGates(rooms [][]int) {
	if len(rooms) == 0 {
		return
	}

	m, n := len(rooms), len(rooms[0])
	queue := [][]int{}

	// Собираем все gates
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if rooms[i][j] == 0 {
				queue = append(queue, []int{i, j})
			}
		}
	}

	dirs := [][]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}

	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]

		for _, d := range dirs {
			ni, nj := cell[0]+d[0], cell[1]+d[1]
			if ni >= 0 && ni < m && nj >= 0 && nj < n && rooms[ni][nj] == INF {
				rooms[ni][nj] = rooms[cell[0]][cell[1]] + 1
				queue = append(queue, []int{ni, nj})
			}
		}
	}
}

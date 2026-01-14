package bfs

// LeetCode 994: Rotting Oranges
// Multi-source BFS
// Time: O(m*n), Space: O(m*n)

func orangesRotting(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	queue := [][]int{}
	fresh := 0

	// Собираем все гнилые апельсины и считаем свежие
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == 2 {
				queue = append(queue, []int{i, j})
			} else if grid[i][j] == 1 {
				fresh++
			}
		}
	}

	if fresh == 0 {
		return 0
	}

	dirs := [][]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
	minutes := 0

	for len(queue) > 0 {
		size := len(queue)
		for i := 0; i < size; i++ {
			cell := queue[0]
			queue = queue[1:]

			for _, d := range dirs {
				ni, nj := cell[0]+d[0], cell[1]+d[1]
				if ni >= 0 && ni < m && nj >= 0 && nj < n && grid[ni][nj] == 1 {
					grid[ni][nj] = 2
					fresh--
					queue = append(queue, []int{ni, nj})
				}
			}
		}
		if len(queue) > 0 {
			minutes++
		}
	}

	if fresh > 0 {
		return -1
	}
	return minutes
}

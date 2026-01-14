package dijkstra

import (
	"container/heap"
	"math"
)

// LeetCode 1631: Path With Minimum Effort
// Modified Dijkstra — минимизируем максимальную разницу
// Time: O(m*n log(m*n)), Space: O(m*n)

type cell struct {
	effort, row, col int
}

type CellHeap []cell

func (h CellHeap) Len() int           { return len(h) }
func (h CellHeap) Less(i, j int) bool { return h[i].effort < h[j].effort }
func (h CellHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *CellHeap) Push(x any)        { *h = append(*h, x.(cell)) }
func (h *CellHeap) Pop() any          { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }

func minimumEffortPath(heights [][]int) int {
	m, n := len(heights), len(heights[0])
	dist := make([][]int, m)
	for i := range dist {
		dist[i] = make([]int, n)
		for j := range dist[i] {
			dist[i][j] = math.MaxInt
		}
	}
	dist[0][0] = 0

	pq := &CellHeap{{0, 0, 0}}
	heap.Init(pq)
	dirs := [][]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(cell)
		if cur.row == m-1 && cur.col == n-1 {
			return cur.effort
		}
		if cur.effort > dist[cur.row][cur.col] {
			continue
		}

		for _, d := range dirs {
			nr, nc := cur.row+d[0], cur.col+d[1]
			if nr >= 0 && nr < m && nc >= 0 && nc < n {
				diff := abs(heights[nr][nc] - heights[cur.row][cur.col])
				newEffort := max(cur.effort, diff)
				if newEffort < dist[nr][nc] {
					dist[nr][nc] = newEffort
					heap.Push(pq, cell{newEffort, nr, nc})
				}
			}
		}
	}
	return 0
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

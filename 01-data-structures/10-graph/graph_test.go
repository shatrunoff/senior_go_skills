package graph

import "testing"

func TestNumIslands(t *testing.T) {
	grid := [][]byte{
		{'1', '1', '1', '1', '0'},
		{'1', '1', '0', '1', '0'},
		{'1', '1', '0', '0', '0'},
		{'0', '0', '0', '0', '0'},
	}
	if got := numIslands(grid); got != 1 {
		t.Errorf("numIslands() = %d, want 1", got)
	}
}

func TestCloneGraph(t *testing.T) {
	n1 := &Node{Val: 1}
	n2 := &Node{Val: 2}
	n1.Neighbors = []*Node{n2}
	n2.Neighbors = []*Node{n1}

	clone := cloneGraph(n1)
	if clone == n1 {
		t.Error("should be different pointer")
	}
	if clone.Val != 1 {
		t.Errorf("clone.Val = %d, want 1", clone.Val)
	}
}

func TestCanFinish(t *testing.T) {
	if !canFinish(2, [][]int{{1, 0}}) {
		t.Error("should be able to finish")
	}
	if canFinish(2, [][]int{{1, 0}, {0, 1}}) {
		t.Error("should not be able to finish (cycle)")
	}
}

func TestPacificAtlantic(t *testing.T) {
	heights := [][]int{
		{1, 2, 2, 3, 5},
		{3, 2, 3, 4, 4},
		{2, 4, 5, 3, 1},
		{6, 7, 1, 4, 5},
		{5, 1, 1, 2, 4},
	}
	got := pacificAtlantic(heights)
	if len(got) != 7 {
		t.Errorf("expected 7 cells, got %d", len(got))
	}
}

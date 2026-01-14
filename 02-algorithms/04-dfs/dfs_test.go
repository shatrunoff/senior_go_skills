package dfs

import "testing"

func TestHasPathSum(t *testing.T) {
	root := &TreeNode{5,
		&TreeNode{4, &TreeNode{11, &TreeNode{Val: 7}, &TreeNode{Val: 2}}, nil},
		&TreeNode{8, &TreeNode{Val: 13}, &TreeNode{4, nil, &TreeNode{Val: 1}}},
	}
	if !hasPathSum(root, 22) {
		t.Error("should find path sum 22")
	}
}

func TestNumIslands(t *testing.T) {
	grid := [][]byte{
		{'1', '1', '0', '0', '0'},
		{'1', '1', '0', '0', '0'},
		{'0', '0', '1', '0', '0'},
		{'0', '0', '0', '1', '1'},
	}
	if got := numIslands(grid); got != 3 {
		t.Errorf("numIslands() = %d, want 3", got)
	}
}

func TestMaxAreaOfIsland(t *testing.T) {
	grid := [][]int{
		{0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 0, 0, 0},
		{0, 1, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 1, 0, 0, 1, 1, 0, 0, 1, 0, 1, 0, 0},
		{0, 1, 0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0},
	}
	if got := maxAreaOfIsland(grid); got != 6 {
		t.Errorf("maxAreaOfIsland() = %d, want 6", got)
	}
}

func TestExist(t *testing.T) {
	board := [][]byte{
		{'A', 'B', 'C', 'E'},
		{'S', 'F', 'C', 'S'},
		{'A', 'D', 'E', 'E'},
	}
	if !exist(board, "ABCCED") {
		t.Error("should find ABCCED")
	}
}

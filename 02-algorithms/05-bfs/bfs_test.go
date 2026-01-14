package bfs

import "testing"

func TestLevelOrder(t *testing.T) {
	root := &TreeNode{3,
		&TreeNode{Val: 9},
		&TreeNode{20, &TreeNode{Val: 15}, &TreeNode{Val: 7}},
	}
	got := levelOrder(root)
	if len(got) != 3 {
		t.Errorf("expected 3 levels, got %d", len(got))
	}
}

func TestOrangesRotting(t *testing.T) {
	grid := [][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}
	if got := orangesRotting(grid); got != 4 {
		t.Errorf("orangesRotting() = %d, want 4", got)
	}
}

func TestWallsAndGates(t *testing.T) {
	rooms := [][]int{
		{INF, -1, 0, INF},
		{INF, INF, INF, -1},
		{INF, -1, INF, -1},
		{0, -1, INF, INF},
	}
	wallsAndGates(rooms)
	if rooms[0][0] != 3 {
		t.Errorf("rooms[0][0] = %d, want 3", rooms[0][0])
	}
}

func TestLadderLength(t *testing.T) {
	wordList := []string{"hot", "dot", "dog", "lot", "log", "cog"}
	if got := ladderLength("hit", "cog", wordList); got != 5 {
		t.Errorf("ladderLength() = %d, want 5", got)
	}
}

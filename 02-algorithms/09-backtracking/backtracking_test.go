package backtracking

import "testing"

func TestSubsets(t *testing.T) {
	got := subsets([]int{1, 2, 3})
	if len(got) != 8 {
		t.Errorf("expected 8 subsets, got %d", len(got))
	}
}

func TestPermute(t *testing.T) {
	got := permute([]int{1, 2, 3})
	if len(got) != 6 {
		t.Errorf("expected 6 permutations, got %d", len(got))
	}
}

func TestCombinationSum(t *testing.T) {
	got := combinationSum([]int{2, 3, 6, 7}, 7)
	if len(got) != 2 {
		t.Errorf("expected 2 combinations, got %d", len(got))
	}
}

func TestSolveNQueens(t *testing.T) {
	got := solveNQueens(4)
	if len(got) != 2 {
		t.Errorf("expected 2 solutions, got %d", len(got))
	}
}

func TestPartition(t *testing.T) {
	got := partition("aab")
	if len(got) != 2 {
		t.Errorf("expected 2 partitions, got %d", len(got))
	}
}

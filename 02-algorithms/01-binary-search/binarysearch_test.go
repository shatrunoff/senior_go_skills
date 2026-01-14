package binarysearch

import "testing"

func TestSearch(t *testing.T) {
	nums := []int{-1, 0, 3, 5, 9, 12}
	if got := search(nums, 9); got != 4 {
		t.Errorf("search() = %d, want 4", got)
	}
	if got := search(nums, 2); got != -1 {
		t.Errorf("search() = %d, want -1", got)
	}
}

func TestSearchRotated(t *testing.T) {
	nums := []int{4, 5, 6, 7, 0, 1, 2}
	if got := searchRotated(nums, 0); got != 4 {
		t.Errorf("searchRotated() = %d, want 4", got)
	}
}

func TestFindMin(t *testing.T) {
	nums := []int{3, 4, 5, 1, 2}
	if got := findMin(nums); got != 1 {
		t.Errorf("findMin() = %d, want 1", got)
	}
}

func TestSearchMatrix(t *testing.T) {
	matrix := [][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}}
	if !searchMatrix(matrix, 3) {
		t.Error("should find 3")
	}
	if searchMatrix(matrix, 13) {
		t.Error("should not find 13")
	}
}

func TestMinEatingSpeed(t *testing.T) {
	piles := []int{3, 6, 7, 11}
	if got := minEatingSpeed(piles, 8); got != 4 {
		t.Errorf("minEatingSpeed() = %d, want 4", got)
	}
}

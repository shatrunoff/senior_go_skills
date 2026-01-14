package prefixsum

import "testing"

func TestNumArray(t *testing.T) {
	na := Constructor([]int{-2, 0, 3, -5, 2, -1})
	if got := na.SumRange(0, 2); got != 1 {
		t.Errorf("SumRange(0,2) = %d, want 1", got)
	}
	if got := na.SumRange(2, 5); got != -1 {
		t.Errorf("SumRange(2,5) = %d, want -1", got)
	}
}

func TestSubarraySum(t *testing.T) {
	nums := []int{1, 1, 1}
	if got := subarraySum(nums, 2); got != 2 {
		t.Errorf("subarraySum() = %d, want 2", got)
	}
}

func TestNumMatrix(t *testing.T) {
	matrix := [][]int{
		{3, 0, 1, 4, 2},
		{5, 6, 3, 2, 1},
		{1, 2, 0, 1, 5},
		{4, 1, 0, 1, 7},
		{1, 0, 3, 0, 5},
	}
	nm := ConstructorMatrix(matrix)
	if got := nm.SumRegion(2, 1, 4, 3); got != 8 {
		t.Errorf("SumRegion() = %d, want 8", got)
	}
}

func TestFindMaxLength(t *testing.T) {
	nums := []int{0, 1, 0}
	if got := findMaxLength(nums); got != 2 {
		t.Errorf("findMaxLength() = %d, want 2", got)
	}
}

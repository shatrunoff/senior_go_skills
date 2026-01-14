package divideconquer

import (
	"math"
	"testing"
)

func TestMaxSubArray(t *testing.T) {
	nums := []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}
	if got := maxSubArray(nums); got != 6 {
		t.Errorf("maxSubArray() = %d, want 6", got)
	}
}

func TestMajorityElement(t *testing.T) {
	nums := []int{3, 2, 3}
	if got := majorityElement(nums); got != 3 {
		t.Errorf("majorityElement() = %d, want 3", got)
	}
}

func TestMyPow(t *testing.T) {
	if got := myPow(2.0, 10); math.Abs(got-1024.0) > 0.0001 {
		t.Errorf("myPow(2,10) = %f, want 1024", got)
	}
	if got := myPow(2.0, -2); math.Abs(got-0.25) > 0.0001 {
		t.Errorf("myPow(2,-2) = %f, want 0.25", got)
	}
}

func TestSearchMatrix(t *testing.T) {
	matrix := [][]int{
		{1, 4, 7, 11, 15},
		{2, 5, 8, 12, 19},
		{3, 6, 9, 16, 22},
		{10, 13, 14, 17, 24},
		{18, 21, 23, 26, 30},
	}
	if !searchMatrix(matrix, 5) {
		t.Error("should find 5")
	}
	if searchMatrix(matrix, 20) {
		t.Error("should not find 20")
	}
}

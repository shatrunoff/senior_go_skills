package kadane

import "testing"

func TestMaxSubArray(t *testing.T) {
	nums := []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}
	if got := maxSubArray(nums); got != 6 {
		t.Errorf("maxSubArray() = %d, want 6", got)
	}
}

func TestMaxSubarraySumCircular(t *testing.T) {
	nums := []int{5, -3, 5}
	if got := maxSubarraySumCircular(nums); got != 10 {
		t.Errorf("maxSubarraySumCircular() = %d, want 10", got)
	}
}

func TestMaxProduct(t *testing.T) {
	nums := []int{2, 3, -2, 4}
	if got := maxProduct(nums); got != 6 {
		t.Errorf("maxProduct() = %d, want 6", got)
	}
}

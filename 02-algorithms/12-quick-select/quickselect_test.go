package quickselect

import "testing"

func TestFindKthLargest(t *testing.T) {
	nums := []int{3, 2, 1, 5, 6, 4}
	if got := findKthLargest(nums, 2); got != 5 {
		t.Errorf("findKthLargest() = %d, want 5", got)
	}
}

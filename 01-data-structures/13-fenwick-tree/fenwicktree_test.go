package fenwicktree

import "testing"

func TestNumArray(t *testing.T) {
	na := Constructor([]int{1, 3, 5})
	if got := na.SumRange(0, 2); got != 9 {
		t.Errorf("SumRange(0,2) = %d, want 9", got)
	}
	na.Update(1, 2)
	if got := na.SumRange(0, 2); got != 8 {
		t.Errorf("SumRange(0,2) = %d, want 8", got)
	}
}

func TestCountRangeSum(t *testing.T) {
	nums := []int{-2, 5, -1}
	if got := countRangeSum(nums, -2, 2); got != 3 {
		t.Errorf("countRangeSum() = %d, want 3", got)
	}
}

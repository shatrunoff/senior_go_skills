package dutchflag

import "testing"

func TestSortColors(t *testing.T) {
	nums := []int{2, 0, 2, 1, 1, 0}
	sortColors(nums)
	want := []int{0, 0, 1, 1, 2, 2}
	for i := range nums {
		if nums[i] != want[i] {
			t.Errorf("got %v, want %v", nums, want)
			break
		}
	}
}

func TestMoveZeroes(t *testing.T) {
	nums := []int{0, 1, 0, 3, 12}
	moveZeroes(nums)
	want := []int{1, 3, 12, 0, 0}
	for i := range nums {
		if nums[i] != want[i] {
			t.Errorf("got %v, want %v", nums, want)
			break
		}
	}
}

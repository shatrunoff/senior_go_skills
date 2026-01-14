package quicksort

import "testing"

func TestSortArray(t *testing.T) {
	nums := []int{5, 2, 3, 1}
	got := sortArray(nums)
	want := []int{1, 2, 3, 5}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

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

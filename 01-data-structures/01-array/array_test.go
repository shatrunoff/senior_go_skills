package array

import "testing"

func TestTwoSum(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   []int
	}{
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
		{[]int{3, 2, 4}, 6, []int{1, 2}},
		{[]int{3, 3}, 6, []int{0, 1}},
	}
	for _, tt := range tests {
		got := twoSum(tt.nums, tt.target)
		if got[0] != tt.want[0] || got[1] != tt.want[1] {
			t.Errorf("twoSum(%v, %d) = %v, want %v", tt.nums, tt.target, got, tt.want)
		}
	}
}

func TestContainsDuplicate(t *testing.T) {
	tests := []struct {
		nums []int
		want bool
	}{
		{[]int{1, 2, 3, 1}, true},
		{[]int{1, 2, 3, 4}, false},
	}
	for _, tt := range tests {
		if got := containsDuplicate(tt.nums); got != tt.want {
			t.Errorf("containsDuplicate(%v) = %v, want %v", tt.nums, got, tt.want)
		}
	}
}

func TestProductExceptSelf(t *testing.T) {
	nums := []int{1, 2, 3, 4}
	want := []int{24, 12, 8, 6}
	got := productExceptSelf(nums)
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("productExceptSelf(%v) = %v, want %v", nums, got, want)
			break
		}
	}
}

func TestMaxSubArray(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{[]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{[]int{1}, 1},
		{[]int{5, 4, -1, 7, 8}, 23},
	}
	for _, tt := range tests {
		if got := maxSubArray(tt.nums); got != tt.want {
			t.Errorf("maxSubArray(%v) = %d, want %d", tt.nums, got, tt.want)
		}
	}
}

func TestMerge(t *testing.T) {
	intervals := [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}
	want := [][]int{{1, 6}, {8, 10}, {15, 18}}
	got := merge(intervals)
	if len(got) != len(want) {
		t.Errorf("merge() = %v, want %v", got, want)
	}
}

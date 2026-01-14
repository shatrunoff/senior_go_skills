package monotonicstack

import "testing"

func TestNextGreaterElement(t *testing.T) {
	nums1 := []int{4, 1, 2}
	nums2 := []int{1, 3, 4, 2}
	got := nextGreaterElement(nums1, nums2)
	want := []int{-1, 3, -1}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestDailyTemperatures(t *testing.T) {
	temps := []int{73, 74, 75, 71, 69, 72, 76, 73}
	got := dailyTemperatures(temps)
	want := []int{1, 1, 4, 2, 1, 1, 0, 0}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestLargestRectangleArea(t *testing.T) {
	heights := []int{2, 1, 5, 6, 2, 3}
	if got := largestRectangleArea(heights); got != 10 {
		t.Errorf("largestRectangleArea() = %d, want 10", got)
	}
}

func TestTrap(t *testing.T) {
	height := []int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}
	if got := trap(height); got != 6 {
		t.Errorf("trap() = %d, want 6", got)
	}
}

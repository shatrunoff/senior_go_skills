package twopointers

import "testing"

func TestIsPalindrome(t *testing.T) {
	if !isPalindrome("A man, a plan, a canal: Panama") {
		t.Error("should be palindrome")
	}
	if isPalindrome("race a car") {
		t.Error("should not be palindrome")
	}
}

func TestTwoSum(t *testing.T) {
	got := twoSum([]int{2, 7, 11, 15}, 9)
	if got[0] != 1 || got[1] != 2 {
		t.Errorf("got %v, want [1,2]", got)
	}
}

func TestThreeSum(t *testing.T) {
	got := threeSum([]int{-1, 0, 1, 2, -1, -4})
	if len(got) != 2 {
		t.Errorf("expected 2 triplets, got %d", len(got))
	}
}

func TestMaxArea(t *testing.T) {
	height := []int{1, 8, 6, 2, 5, 4, 8, 3, 7}
	if got := maxArea(height); got != 49 {
		t.Errorf("maxArea() = %d, want 49", got)
	}
}

func TestTrap(t *testing.T) {
	height := []int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}
	if got := trap(height); got != 6 {
		t.Errorf("trap() = %d, want 6", got)
	}
}

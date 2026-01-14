package slidingwindow

import "testing"

func TestMaxProfit(t *testing.T) {
	prices := []int{7, 1, 5, 3, 6, 4}
	if got := maxProfit(prices); got != 5 {
		t.Errorf("maxProfit() = %d, want 5", got)
	}
}

func TestLengthOfLongestSubstring(t *testing.T) {
	if got := lengthOfLongestSubstring("abcabcbb"); got != 3 {
		t.Errorf("got %d, want 3", got)
	}
	if got := lengthOfLongestSubstring("bbbbb"); got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func TestCharacterReplacement(t *testing.T) {
	if got := characterReplacement("ABAB", 2); got != 4 {
		t.Errorf("got %d, want 4", got)
	}
	if got := characterReplacement("AABABBA", 1); got != 4 {
		t.Errorf("got %d, want 4", got)
	}
}

func TestMinWindow(t *testing.T) {
	if got := minWindow("ADOBECODEBANC", "ABC"); got != "BANC" {
		t.Errorf("got %q, want BANC", got)
	}
}

func TestCheckInclusion(t *testing.T) {
	if !checkInclusion("ab", "eidbaooo") {
		t.Error("should find permutation")
	}
	if checkInclusion("ab", "eidboaoo") {
		t.Error("should not find permutation")
	}
}

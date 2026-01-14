package kmp

import "testing"

func TestStrStr(t *testing.T) {
	if got := strStr("hello", "ll"); got != 2 {
		t.Errorf("strStr() = %d, want 2", got)
	}
	if got := strStr("aaaaa", "bba"); got != -1 {
		t.Errorf("strStr() = %d, want -1", got)
	}
}

func TestRepeatedSubstringPattern(t *testing.T) {
	if !repeatedSubstringPattern("abab") {
		t.Error("abab should be repeated")
	}
	if repeatedSubstringPattern("aba") {
		t.Error("aba should not be repeated")
	}
}

func TestShortestPalindrome(t *testing.T) {
	if got := shortestPalindrome("aacecaaa"); got != "aaacecaaa" {
		t.Errorf("shortestPalindrome() = %q, want aaacecaaa", got)
	}
}

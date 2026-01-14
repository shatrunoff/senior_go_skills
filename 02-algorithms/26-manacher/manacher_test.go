package manacher

import "testing"

func TestLongestPalindrome(t *testing.T) {
	got := longestPalindrome("babad")
	if got != "bab" && got != "aba" {
		t.Errorf("longestPalindrome() = %q, want bab or aba", got)
	}
}

func TestLongestPalindromeSimple(t *testing.T) {
	got := longestPalindromeSimple("cbbd")
	if got != "bb" {
		t.Errorf("longestPalindromeSimple() = %q, want bb", got)
	}
}

func TestCountSubstrings(t *testing.T) {
	if got := countSubstrings("abc"); got != 3 {
		t.Errorf("countSubstrings(abc) = %d, want 3", got)
	}
	if got := countSubstrings("aaa"); got != 6 {
		t.Errorf("countSubstrings(aaa) = %d, want 6", got)
	}
}

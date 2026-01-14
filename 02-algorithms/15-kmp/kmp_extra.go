package kmp

// LeetCode 459: Repeated Substring Pattern
// Time: O(n), Space: O(n)

func repeatedSubstringPattern(s string) bool {
	n := len(s)
	lps := buildLPS(s)
	length := lps[n-1]
	return length > 0 && n%(n-length) == 0
}

// LeetCode 214: Shortest Palindrome
// Time: O(n), Space: O(n)

func shortestPalindrome(s string) string {
	if len(s) == 0 {
		return s
	}

	// Найти longest palindrome prefix
	rev := reverse(s)
	combined := s + "#" + rev
	lps := buildLPS(combined)

	// Добавить недостающую часть в начало
	toAdd := rev[:len(s)-lps[len(combined)-1]]
	return toAdd + s
}

func reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

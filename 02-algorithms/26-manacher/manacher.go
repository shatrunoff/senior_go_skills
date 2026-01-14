package manacher

// LeetCode 5: Longest Palindromic Substring
// Manacher's Algorithm: O(n) time, O(n) space

func longestPalindrome(s string) string {
	// Transform: "abc" -> "#a#b#c#"
	t := make([]byte, 2*len(s)+1)
	for i := range t {
		if i%2 == 0 {
			t[i] = '#'
		} else {
			t[i] = s[i/2]
		}
	}

	n := len(t)
	p := make([]int, n) // p[i] = radius of palindrome centered at i
	center, right := 0, 0
	maxLen, maxCenter := 0, 0

	for i := 0; i < n; i++ {
		if i < right {
			p[i] = min(right-i, p[2*center-i])
		}

		// Expand
		for i-p[i]-1 >= 0 && i+p[i]+1 < n && t[i-p[i]-1] == t[i+p[i]+1] {
			p[i]++
		}

		// Update center and right
		if i+p[i] > right {
			center = i
			right = i + p[i]
		}

		if p[i] > maxLen {
			maxLen = p[i]
			maxCenter = i
		}
	}

	start := (maxCenter - maxLen) / 2
	return s[start : start+maxLen]
}

// Simpler O(n²) expand around center approach
func longestPalindromeSimple(s string) string {
	if len(s) == 0 {
		return ""
	}

	start, end := 0, 0

	for i := 0; i < len(s); i++ {
		len1 := expand(s, i, i)
		len2 := expand(s, i, i+1)
		maxLen := max(len1, len2)
		if maxLen > end-start {
			start = i - (maxLen-1)/2
			end = i + maxLen/2
		}
	}
	return s[start : end+1]
}

func expand(s string, l, r int) int {
	for l >= 0 && r < len(s) && s[l] == s[r] {
		l--
		r++
	}
	return r - l - 1
}

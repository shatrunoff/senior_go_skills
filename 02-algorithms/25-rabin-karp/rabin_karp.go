package rabinkarp

const (
	base = 26
	mod  = 1e9 + 7
)

// Rabin-Karp Algorithm
// Time: O(n+m) average, O(nm) worst

func rabinKarp(text, pattern string) int {
	n, m := len(text), len(pattern)
	if m > n {
		return -1
	}

	// Compute hash of pattern and first window
	patternHash := 0
	textHash := 0
	h := 1

	for i := 0; i < m-1; i++ {
		h = (h * base) % int(mod)
	}

	for i := 0; i < m; i++ {
		patternHash = (patternHash*base + int(pattern[i])) % int(mod)
		textHash = (textHash*base + int(text[i])) % int(mod)
	}

	for i := 0; i <= n-m; i++ {
		if patternHash == textHash {
			if text[i:i+m] == pattern {
				return i
			}
		}

		if i < n-m {
			textHash = (base*(textHash-int(text[i])*h) + int(text[i+m])) % int(mod)
			if textHash < 0 {
				textHash += int(mod)
			}
		}
	}
	return -1
}

// LeetCode 187: Repeated DNA Sequences
func findRepeatedDnaSequences(s string) []string {
	if len(s) <= 10 {
		return nil
	}

	seen := make(map[string]int)
	var res []string

	for i := 0; i <= len(s)-10; i++ {
		sub := s[i : i+10]
		seen[sub]++
		if seen[sub] == 2 {
			res = append(res, sub)
		}
	}
	return res
}

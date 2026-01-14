package manacher

// LeetCode 647: Palindromic Substrings
// Time: O(n), Space: O(n)

func countSubstrings(s string) int {
	// Transform
	t := make([]byte, 2*len(s)+1)
	for i := range t {
		if i%2 == 0 {
			t[i] = '#'
		} else {
			t[i] = s[i/2]
		}
	}

	n := len(t)
	p := make([]int, n)
	center, right := 0, 0
	count := 0

	for i := 0; i < n; i++ {
		if i < right {
			p[i] = min(right-i, p[2*center-i])
		}

		for i-p[i]-1 >= 0 && i+p[i]+1 < n && t[i-p[i]-1] == t[i+p[i]+1] {
			p[i]++
		}

		if i+p[i] > right {
			center = i
			right = i + p[i]
		}

		// Каждый радиус p[i] соответствует (p[i]+1)/2 палиндромам
		count += (p[i] + 1) / 2
	}
	return count
}

package backtracking

// LeetCode 131: Palindrome Partitioning
// Time: O(n * 2^n), Space: O(n)

func partition(s string) [][]string {
	var res [][]string
	var backtrack func(start int, path []string)

	backtrack = func(start int, path []string) {
		if start == len(s) {
			tmp := make([]string, len(path))
			copy(tmp, path)
			res = append(res, tmp)
			return
		}

		for end := start + 1; end <= len(s); end++ {
			if isPalindrome(s, start, end-1) {
				path = append(path, s[start:end])
				backtrack(end, path)
				path = path[:len(path)-1]
			}
		}
	}

	backtrack(0, []string{})
	return res
}

func isPalindrome(s string, l, r int) bool {
	for l < r {
		if s[l] != s[r] {
			return false
		}
		l++
		r--
	}
	return true
}

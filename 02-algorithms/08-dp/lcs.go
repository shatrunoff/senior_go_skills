package dp

// LeetCode 1143: Longest Common Subsequence
// Time: O(m*n), Space: O(min(m,n))

func longestCommonSubsequence(text1 string, text2 string) int {
	m, n := len(text1), len(text2)
	if m < n {
		text1, text2 = text2, text1
		m, n = n, m
	}

	prev := make([]int, n+1)
	cur := make([]int, n+1)

	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if text1[i-1] == text2[j-1] {
				cur[j] = prev[j-1] + 1
			} else {
				cur[j] = max(prev[j], cur[j-1])
			}
		}
		prev, cur = cur, prev
	}
	return prev[n]
}

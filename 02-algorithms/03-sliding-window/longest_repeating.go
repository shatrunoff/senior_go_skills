package slidingwindow

// LeetCode 424: Longest Repeating Character Replacement
// Time: O(n), Space: O(26)

func characterReplacement(s string, k int) int {
	count := [26]int{}
	left := 0
	maxFreq := 0
	maxLen := 0

	for right := 0; right < len(s); right++ {
		count[s[right]-'A']++
		maxFreq = max(maxFreq, count[s[right]-'A'])

		// Если нужно заменить больше k символов — сужаем
		for right-left+1-maxFreq > k {
			count[s[left]-'A']--
			left++
		}
		maxLen = max(maxLen, right-left+1)
	}
	return maxLen
}

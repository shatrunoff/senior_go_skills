package slidingwindow

// LeetCode 3: Longest Substring Without Repeating Characters
// Time: O(n), Space: O(min(n, alphabet))

func lengthOfLongestSubstring(s string) int {
	lastSeen := make(map[byte]int)
	left := 0
	maxLen := 0

	for right := 0; right < len(s); right++ {
		if idx, ok := lastSeen[s[right]]; ok && idx >= left {
			left = idx + 1
		}
		lastSeen[s[right]] = right
		maxLen = max(maxLen, right-left+1)
	}
	return maxLen
}

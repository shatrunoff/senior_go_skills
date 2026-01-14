package dp

import "sort"

// LeetCode 300: Longest Increasing Subsequence
// Time: O(n log n), Space: O(n)

func lengthOfLIS(nums []int) int {
	// tails[i] = минимальный последний элемент LIS длины i+1
	tails := []int{}

	for _, n := range nums {
		pos := sort.SearchInts(tails, n)
		if pos == len(tails) {
			tails = append(tails, n)
		} else {
			tails[pos] = n
		}
	}
	return len(tails)
}

// O(n²) версия для понимания
func lengthOfLISQuadratic(nums []int) int {
	n := len(nums)
	dp := make([]int, n)
	for i := range dp {
		dp[i] = 1
	}

	maxLen := 1
	for i := 1; i < n; i++ {
		for j := 0; j < i; j++ {
			if nums[j] < nums[i] {
				dp[i] = max(dp[i], dp[j]+1)
			}
		}
		maxLen = max(maxLen, dp[i])
	}
	return maxLen
}

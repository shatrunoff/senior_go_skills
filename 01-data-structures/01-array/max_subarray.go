package array

// LeetCode 53: Maximum Subarray (Kadane's Algorithm)
// Time: O(n), Space: O(1)

func maxSubArray(nums []int) int {
	maxSum, curSum := nums[0], nums[0]
	for i := 1; i < len(nums); i++ {
		curSum = max(nums[i], curSum+nums[i])
		maxSum = max(maxSum, curSum)
	}
	return maxSum
}

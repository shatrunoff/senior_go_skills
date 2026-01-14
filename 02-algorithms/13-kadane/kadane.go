package kadane

// LeetCode 53: Maximum Subarray
// Time: O(n), Space: O(1)

func maxSubArray(nums []int) int {
	maxSum, curSum := nums[0], nums[0]
	for i := 1; i < len(nums); i++ {
		curSum = max(nums[i], curSum+nums[i])
		maxSum = max(maxSum, curSum)
	}
	return maxSum
}

// LeetCode 918: Maximum Sum Circular Subarray
func maxSubarraySumCircular(nums []int) int {
	total, maxSum, minSum := 0, nums[0], nums[0]
	curMax, curMin := 0, 0

	for _, n := range nums {
		curMax = max(curMax+n, n)
		maxSum = max(maxSum, curMax)
		curMin = min(curMin+n, n)
		minSum = min(minSum, curMin)
		total += n
	}

	if maxSum < 0 {
		return maxSum
	}
	return max(maxSum, total-minSum)
}

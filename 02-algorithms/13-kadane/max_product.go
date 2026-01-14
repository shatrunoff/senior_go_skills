package kadane

// LeetCode 152: Maximum Product Subarray
// Time: O(n), Space: O(1)

func maxProduct(nums []int) int {
	maxP, minP, result := nums[0], nums[0], nums[0]

	for i := 1; i < len(nums); i++ {
		if nums[i] < 0 {
			maxP, minP = minP, maxP
		}
		maxP = max(nums[i], maxP*nums[i])
		minP = min(nums[i], minP*nums[i])
		result = max(result, maxP)
	}
	return result
}

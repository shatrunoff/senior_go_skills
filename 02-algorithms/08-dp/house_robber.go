package dp

// LeetCode 198: House Robber
// Time: O(n), Space: O(1)

func rob(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}
	prev, cur := nums[0], max(nums[0], nums[1])
	for i := 2; i < len(nums); i++ {
		prev, cur = cur, max(cur, prev+nums[i])
	}
	return cur
}

// LeetCode 213: House Robber II (circular)
func robII(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}
	return max(robRange(nums, 0, len(nums)-2), robRange(nums, 1, len(nums)-1))
}

func robRange(nums []int, start, end int) int {
	prev, cur := 0, 0
	for i := start; i <= end; i++ {
		prev, cur = cur, max(cur, prev+nums[i])
	}
	return cur
}

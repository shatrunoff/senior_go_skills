package binarysearch

// LeetCode 153: Find Minimum in Rotated Sorted Array
// Time: O(log n), Space: O(1)

func findMin(nums []int) int {
	lo, hi := 0, len(nums)-1

	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] > nums[hi] {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return nums[lo]
}

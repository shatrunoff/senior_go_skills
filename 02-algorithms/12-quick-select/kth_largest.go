package quickselect

import "math/rand"

// LeetCode 215: Kth Largest Element in an Array
// Time: O(n) average, Space: O(1)

func findKthLargest(nums []int, k int) int {
	k = len(nums) - k // convert to k-th smallest
	lo, hi := 0, len(nums)-1

	for lo < hi {
		pivot := partition(nums, lo, hi)
		if pivot == k {
			break
		} else if pivot < k {
			lo = pivot + 1
		} else {
			hi = pivot - 1
		}
	}
	return nums[k]
}

func partition(nums []int, lo, hi int) int {
	// Random pivot
	pivotIdx := lo + rand.Intn(hi-lo+1)
	nums[pivotIdx], nums[hi] = nums[hi], nums[pivotIdx]

	pivot := nums[hi]
	i := lo

	for j := lo; j < hi; j++ {
		if nums[j] < pivot {
			nums[i], nums[j] = nums[j], nums[i]
			i++
		}
	}

	nums[i], nums[hi] = nums[hi], nums[i]
	return i
}

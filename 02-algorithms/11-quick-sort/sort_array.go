package quicksort

import "math/rand"

// LeetCode 912: Sort an Array (Quick Sort)
// Time: O(n log n) average, Space: O(log n)

func sortArray(nums []int) []int {
	quickSort(nums, 0, len(nums)-1)
	return nums
}

func quickSort(nums []int, lo, hi int) {
	if lo >= hi {
		return
	}

	// Random pivot для избежания worst case
	pivotIdx := lo + rand.Intn(hi-lo+1)
	nums[pivotIdx], nums[hi] = nums[hi], nums[pivotIdx]

	pivot := partition(nums, lo, hi)
	quickSort(nums, lo, pivot-1)
	quickSort(nums, pivot+1, hi)
}

func partition(nums []int, lo, hi int) int {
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

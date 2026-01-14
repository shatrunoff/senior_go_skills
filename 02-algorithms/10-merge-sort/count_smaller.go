package mergesort

// LeetCode 315: Count of Smaller Numbers After Self
// Modified merge sort с подсчётом инверсий
// Time: O(n log n), Space: O(n)

func countSmaller(nums []int) []int {
	n := len(nums)
	counts := make([]int, n)
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}

	mergeCount(nums, indices, counts, 0, n-1)
	return counts
}

func mergeCount(nums []int, indices []int, counts []int, lo, hi int) {
	if lo >= hi {
		return
	}

	mid := lo + (hi-lo)/2
	mergeCount(nums, indices, counts, lo, mid)
	mergeCount(nums, indices, counts, mid+1, hi)

	// Merge
	temp := make([]int, hi-lo+1)
	i, j, k := lo, mid+1, 0
	rightCount := 0

	for i <= mid && j <= hi {
		if nums[indices[j]] < nums[indices[i]] {
			temp[k] = indices[j]
			rightCount++
			j++
		} else {
			temp[k] = indices[i]
			counts[indices[i]] += rightCount
			i++
		}
		k++
	}

	for i <= mid {
		temp[k] = indices[i]
		counts[indices[i]] += rightCount
		i++
		k++
	}

	for j <= hi {
		temp[k] = indices[j]
		j++
		k++
	}

	copy(indices[lo:hi+1], temp)
}

package divideconquer

// LeetCode 53: Maximum Subarray (D&C approach)
func maxSubArray(nums []int) int {
	return divideConquer(nums, 0, len(nums)-1)
}

func divideConquer(nums []int, lo, hi int) int {
	if lo > hi {
		return -1 << 31
	}
	if lo == hi {
		return nums[lo]
	}

	mid := lo + (hi-lo)/2
	left := divideConquer(nums, lo, mid)
	right := divideConquer(nums, mid+1, hi)
	cross := crossSum(nums, lo, mid, hi)

	return max(left, max(right, cross))
}

func crossSum(nums []int, lo, mid, hi int) int {
	leftSum := -1 << 31
	sum := 0
	for i := mid; i >= lo; i-- {
		sum += nums[i]
		leftSum = max(leftSum, sum)
	}

	rightSum := -1 << 31
	sum = 0
	for i := mid + 1; i <= hi; i++ {
		sum += nums[i]
		rightSum = max(rightSum, sum)
	}

	return leftSum + rightSum
}

// LeetCode 169: Majority Element (D&C)
func majorityElement(nums []int) int {
	return majority(nums, 0, len(nums)-1)
}

func majority(nums []int, lo, hi int) int {
	if lo == hi {
		return nums[lo]
	}

	mid := lo + (hi-lo)/2
	left := majority(nums, lo, mid)
	right := majority(nums, mid+1, hi)

	if left == right {
		return left
	}

	leftCount := count(nums, left, lo, hi)
	rightCount := count(nums, right, lo, hi)

	if leftCount > rightCount {
		return left
	}
	return right
}

func count(nums []int, target, lo, hi int) int {
	c := 0
	for i := lo; i <= hi; i++ {
		if nums[i] == target {
			c++
		}
	}
	return c
}

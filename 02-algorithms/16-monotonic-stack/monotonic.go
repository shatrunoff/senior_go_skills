package monotonicstack

// LeetCode 496: Next Greater Element I
func nextGreaterElement(nums1 []int, nums2 []int) []int {
	nextGreater := make(map[int]int)
	stack := []int{}

	for _, n := range nums2 {
		for len(stack) > 0 && stack[len(stack)-1] < n {
			nextGreater[stack[len(stack)-1]] = n
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, n)
	}

	res := make([]int, len(nums1))
	for i, n := range nums1 {
		if v, ok := nextGreater[n]; ok {
			res[i] = v
		} else {
			res[i] = -1
		}
	}
	return res
}

// LeetCode 739: Daily Temperatures
func dailyTemperatures(temperatures []int) []int {
	n := len(temperatures)
	res := make([]int, n)
	stack := []int{}

	for i := 0; i < n; i++ {
		for len(stack) > 0 && temperatures[i] > temperatures[stack[len(stack)-1]] {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			res[j] = i - j
		}
		stack = append(stack, i)
	}
	return res
}

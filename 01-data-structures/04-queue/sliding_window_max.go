package queue

// LeetCode 239: Sliding Window Maximum
// Monotonic decreasing deque
// Time: O(n), Space: O(k)

func maxSlidingWindow(nums []int, k int) []int {
	deque := []int{} // индексы, значения убывают
	res := make([]int, 0, len(nums)-k+1)

	for i, n := range nums {
		// Удаляем элементы вне окна
		if len(deque) > 0 && deque[0] <= i-k {
			deque = deque[1:]
		}

		// Удаляем меньшие элементы с конца
		for len(deque) > 0 && nums[deque[len(deque)-1]] < n {
			deque = deque[:len(deque)-1]
		}

		deque = append(deque, i)

		if i >= k-1 {
			res = append(res, nums[deque[0]])
		}
	}
	return res
}

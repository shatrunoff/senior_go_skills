package array

// LeetCode 238: Product of Array Except Self
// Time: O(n), Space: O(1) — output не считается

func productExceptSelf(nums []int) []int {
	n := len(nums)
	res := make([]int, n)

	// Левые произведения
	res[0] = 1
	for i := 1; i < n; i++ {
		res[i] = res[i-1] * nums[i-1]
	}

	// Правые произведения, накапливаем в переменной
	right := 1
	for i := n - 1; i >= 0; i-- {
		res[i] *= right
		right *= nums[i]
	}

	return res
}

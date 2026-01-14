package bitmanipulation

// LeetCode 136: Single Number
func singleNumber(nums []int) int {
	res := 0
	for _, n := range nums {
		res ^= n
	}
	return res
}

// LeetCode 191: Number of 1 Bits
func hammingWeight(n int) int {
	count := 0
	for n != 0 {
		n &= n - 1
		count++
	}
	return count
}

// LeetCode 338: Counting Bits
func countBits(n int) []int {
	res := make([]int, n+1)
	for i := 1; i <= n; i++ {
		res[i] = res[i>>1] + (i & 1)
	}
	return res
}

// LeetCode 268: Missing Number
func missingNumber(nums []int) int {
	res := len(nums)
	for i, n := range nums {
		res ^= i ^ n
	}
	return res
}

// LeetCode 371: Sum of Two Integers (without + or -)
func getSum(a int, b int) int {
	for b != 0 {
		carry := a & b
		a = a ^ b
		b = carry << 1
	}
	return a
}

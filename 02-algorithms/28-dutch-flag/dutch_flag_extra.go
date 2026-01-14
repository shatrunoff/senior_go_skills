package dutchflag

// LeetCode 283: Move Zeroes
// Time: O(n), Space: O(1)

func moveZeroes(nums []int) {
	insertPos := 0
	for _, n := range nums {
		if n != 0 {
			nums[insertPos] = n
			insertPos++
		}
	}
	for i := insertPos; i < len(nums); i++ {
		nums[i] = 0
	}
}

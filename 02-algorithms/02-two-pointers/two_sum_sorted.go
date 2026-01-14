package twopointers

// LeetCode 167: Two Sum II - Input Array Is Sorted
// Time: O(n), Space: O(1)

func twoSum(numbers []int, target int) []int {
	l, r := 0, len(numbers)-1

	for l < r {
		sum := numbers[l] + numbers[r]
		if sum == target {
			return []int{l + 1, r + 1} // 1-indexed
		} else if sum < target {
			l++
		} else {
			r--
		}
	}
	return nil
}

package hashtable

// LeetCode 128: Longest Consecutive Sequence
// Time: O(n), Space: O(n)

func longestConsecutive(nums []int) int {
	set := make(map[int]struct{}, len(nums))
	for _, n := range nums {
		set[n] = struct{}{}
	}

	maxLen := 0
	for n := range set {
		// Начинаем только с начала последовательности
		if _, ok := set[n-1]; ok {
			continue
		}

		length := 1
		for {
			if _, ok := set[n+length]; ok {
				length++
			} else {
				break
			}
		}
		maxLen = max(maxLen, length)
	}
	return maxLen
}

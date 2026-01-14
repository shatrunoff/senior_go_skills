package hashtable

// LeetCode 560: Subarray Sum Equals K
// Prefix sum + hash map
// Time: O(n), Space: O(n)

func subarraySum(nums []int, k int) int {
	count := 0
	sum := 0
	prefixCount := map[int]int{0: 1}

	for _, n := range nums {
		sum += n
		if c, ok := prefixCount[sum-k]; ok {
			count += c
		}
		prefixCount[sum]++
	}
	return count
}

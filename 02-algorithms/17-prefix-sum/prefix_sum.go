package prefixsum

// LeetCode 303: Range Sum Query - Immutable
type NumArray struct {
	prefix []int
}

func Constructor(nums []int) NumArray {
	prefix := make([]int, len(nums)+1)
	for i, n := range nums {
		prefix[i+1] = prefix[i] + n
	}
	return NumArray{prefix}
}

func (na *NumArray) SumRange(left int, right int) int {
	return na.prefix[right+1] - na.prefix[left]
}

// LeetCode 560: Subarray Sum Equals K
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

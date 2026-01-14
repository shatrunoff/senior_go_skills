package fenwicktree

// LeetCode 307: Range Sum Query - Mutable (BIT version)

type NumArray struct {
	nums []int
	bit  []int
}

func Constructor(nums []int) NumArray {
	n := len(nums)
	na := NumArray{
		nums: make([]int, n),
		bit:  make([]int, n+1),
	}
	for i, v := range nums {
		na.Update(i, v)
	}
	return na
}

func (na *NumArray) Update(index int, val int) {
	delta := val - na.nums[index]
	na.nums[index] = val
	for i := index + 1; i < len(na.bit); i += i & (-i) {
		na.bit[i] += delta
	}
}

func (na *NumArray) prefixSum(i int) int {
	sum := 0
	for ; i > 0; i -= i & (-i) {
		sum += na.bit[i]
	}
	return sum
}

func (na *NumArray) SumRange(left int, right int) int {
	return na.prefixSum(right+1) - na.prefixSum(left)
}

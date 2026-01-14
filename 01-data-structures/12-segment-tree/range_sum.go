package segmenttree

// LeetCode 307: Range Sum Query - Mutable

type NumArray struct {
	tree []int
	n    int
}

func Constructor(nums []int) NumArray {
	n := len(nums)
	tree := make([]int, 2*n)
	copy(tree[n:], nums)

	for i := n - 1; i > 0; i-- {
		tree[i] = tree[2*i] + tree[2*i+1]
	}
	return NumArray{tree, n}
}

func (na *NumArray) Update(index int, val int) {
	i := index + na.n
	na.tree[i] = val
	for i > 1 {
		i /= 2
		na.tree[i] = na.tree[2*i] + na.tree[2*i+1]
	}
}

func (na *NumArray) SumRange(left int, right int) int {
	l, r := left+na.n, right+na.n
	sum := 0
	for l <= r {
		if l%2 == 1 {
			sum += na.tree[l]
			l++
		}
		if r%2 == 0 {
			sum += na.tree[r]
			r--
		}
		l /= 2
		r /= 2
	}
	return sum
}

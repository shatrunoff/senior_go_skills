package segmenttree

import "sort"

// LeetCode 315: Count of Smaller Numbers After Self
// Segment Tree + coordinate compression
// Time: O(n log n), Space: O(n)

func countSmaller(nums []int) []int {
	// Coordinate compression
	sorted := make([]int, len(nums))
	copy(sorted, nums)
	sort.Ints(sorted)

	rank := make(map[int]int)
	r := 0
	for i, n := range sorted {
		if i == 0 || sorted[i] != sorted[i-1] {
			rank[n] = r
			r++
		}
	}

	// Segment tree для подсчёта
	tree := make([]int, 2*r)

	update := func(i int) {
		i += r
		tree[i]++
		for i > 1 {
			i /= 2
			tree[i] = tree[2*i] + tree[2*i+1]
		}
	}

	query := func(l, right int) int {
		sum := 0
		l += r
		right += r
		for l <= right {
			if l%2 == 1 {
				sum += tree[l]
				l++
			}
			if right%2 == 0 {
				sum += tree[right]
				right--
			}
			l /= 2
			right /= 2
		}
		return sum
	}

	res := make([]int, len(nums))
	for i := len(nums) - 1; i >= 0; i-- {
		idx := rank[nums[i]]
		if idx > 0 {
			res[i] = query(0, idx-1)
		}
		update(idx)
	}
	return res
}

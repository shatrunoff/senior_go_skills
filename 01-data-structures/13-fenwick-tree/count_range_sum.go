package fenwicktree

import "sort"

// LeetCode 327: Count of Range Sum
// BIT + coordinate compression
// Time: O(n log n), Space: O(n)

func countRangeSum(nums []int, lower int, upper int) int {
	n := len(nums)
	prefix := make([]int, n+1)
	for i, v := range nums {
		prefix[i+1] = prefix[i] + v
	}

	// Coordinate compression
	sorted := make([]int, 0, 3*(n+1))
	for _, p := range prefix {
		sorted = append(sorted, p, p-lower, p-upper)
	}
	sort.Ints(sorted)

	rank := make(map[int]int)
	r := 1
	for i, v := range sorted {
		if i == 0 || sorted[i] != sorted[i-1] {
			rank[v] = r
			r++
		}
	}

	bit := make([]int, r+1)
	update := func(i int) {
		for ; i <= r; i += i & (-i) {
			bit[i]++
		}
	}
	query := func(i int) int {
		sum := 0
		for ; i > 0; i -= i & (-i) {
			sum += bit[i]
		}
		return sum
	}

	count := 0
	for _, p := range prefix {
		// Count prefix sums in range [p-upper, p-lower]
		count += query(rank[p-lower]) - query(rank[p-upper]-1)
		update(rank[p])
	}
	return count
}

package binarysearch

// LeetCode 875: Koko Eating Bananas
// Binary search on answer
// Time: O(n log m), Space: O(1)

func minEatingSpeed(piles []int, h int) int {
	lo, hi := 1, 0
	for _, p := range piles {
		hi = max(hi, p)
	}

	canFinish := func(k int) bool {
		hours := 0
		for _, p := range piles {
			hours += (p + k - 1) / k // ceil division
		}
		return hours <= h
	}

	for lo < hi {
		mid := lo + (hi-lo)/2
		if canFinish(mid) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

package twopointers

// LeetCode 11: Container With Most Water
// Time: O(n), Space: O(1)

func maxArea(height []int) int {
	l, r := 0, len(height)-1
	maxWater := 0

	for l < r {
		h := min(height[l], height[r])
		maxWater = max(maxWater, h*(r-l))

		if height[l] < height[r] {
			l++
		} else {
			r--
		}
	}
	return maxWater
}

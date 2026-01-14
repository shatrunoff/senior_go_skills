package twopointers

// LeetCode 42: Trapping Rain Water
// Two pointers approach
// Time: O(n), Space: O(1)

func trap(height []int) int {
	if len(height) == 0 {
		return 0
	}

	l, r := 0, len(height)-1
	leftMax, rightMax := height[l], height[r]
	water := 0

	for l < r {
		if leftMax < rightMax {
			l++
			leftMax = max(leftMax, height[l])
			water += leftMax - height[l]
		} else {
			r--
			rightMax = max(rightMax, height[r])
			water += rightMax - height[r]
		}
	}
	return water
}

package monotonicstack

// LeetCode 84: Largest Rectangle in Histogram
// Time: O(n), Space: O(n)

func largestRectangleArea(heights []int) int {
	stack := []int{}
	maxArea := 0
	heights = append(heights, 0) // sentinel

	for i, h := range heights {
		for len(stack) > 0 && h < heights[stack[len(stack)-1]] {
			height := heights[stack[len(stack)-1]]
			stack = stack[:len(stack)-1]
			width := i
			if len(stack) > 0 {
				width = i - stack[len(stack)-1] - 1
			}
			maxArea = max(maxArea, height*width)
		}
		stack = append(stack, i)
	}
	return maxArea
}

// LeetCode 42: Trapping Rain Water (stack approach)
// Time: O(n), Space: O(n)

func trap(height []int) int {
	stack := []int{}
	water := 0

	for i, h := range height {
		for len(stack) > 0 && h > height[stack[len(stack)-1]] {
			bottom := height[stack[len(stack)-1]]
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				break
			}
			left := stack[len(stack)-1]
			width := i - left - 1
			boundedHeight := min(h, height[left]) - bottom
			water += width * boundedHeight
		}
		stack = append(stack, i)
	}
	return water
}

package stack

// LeetCode 84: Largest Rectangle in Histogram
// Monotonic increasing stack
// Time: O(n), Space: O(n)

func largestRectangleArea(heights []int) int {
	stack := []int{} // индексы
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

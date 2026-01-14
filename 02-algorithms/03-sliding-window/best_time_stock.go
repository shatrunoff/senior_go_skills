package slidingwindow

// LeetCode 121: Best Time to Buy and Sell Stock
// Time: O(n), Space: O(1)

func maxProfit(prices []int) int {
	minPrice := prices[0]
	maxProfit := 0

	for _, p := range prices {
		minPrice = min(minPrice, p)
		maxProfit = max(maxProfit, p-minPrice)
	}
	return maxProfit
}

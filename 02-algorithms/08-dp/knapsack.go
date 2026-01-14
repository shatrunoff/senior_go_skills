package dp

// 0/1 Knapsack Problem
// Time: O(n * W), Space: O(W)

func knapsack(weights []int, values []int, W int) int {
	dp := make([]int, W+1)

	for i := 0; i < len(weights); i++ {
		// Идём справа налево чтобы не использовать элемент дважды
		for w := W; w >= weights[i]; w-- {
			dp[w] = max(dp[w], dp[w-weights[i]]+values[i])
		}
	}
	return dp[W]
}

// Unbounded Knapsack (можно брать элемент несколько раз)
func unboundedKnapsack(weights []int, values []int, W int) int {
	dp := make([]int, W+1)

	for w := 1; w <= W; w++ {
		for i := 0; i < len(weights); i++ {
			if weights[i] <= w {
				dp[w] = max(dp[w], dp[w-weights[i]]+values[i])
			}
		}
	}
	return dp[W]
}

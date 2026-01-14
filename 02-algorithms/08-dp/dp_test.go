package dp

import "testing"

func TestClimbStairs(t *testing.T) {
	if got := climbStairs(3); got != 3 {
		t.Errorf("climbStairs(3) = %d, want 3", got)
	}
}

func TestRob(t *testing.T) {
	if got := rob([]int{1, 2, 3, 1}); got != 4 {
		t.Errorf("rob() = %d, want 4", got)
	}
}

func TestCoinChange(t *testing.T) {
	if got := coinChange([]int{1, 2, 5}, 11); got != 3 {
		t.Errorf("coinChange() = %d, want 3", got)
	}
}

func TestLengthOfLIS(t *testing.T) {
	if got := lengthOfLIS([]int{10, 9, 2, 5, 3, 7, 101, 18}); got != 4 {
		t.Errorf("lengthOfLIS() = %d, want 4", got)
	}
}

func TestLongestCommonSubsequence(t *testing.T) {
	if got := longestCommonSubsequence("abcde", "ace"); got != 3 {
		t.Errorf("longestCommonSubsequence() = %d, want 3", got)
	}
}

func TestKnapsack(t *testing.T) {
	weights := []int{1, 2, 3}
	values := []int{6, 10, 12}
	if got := knapsack(weights, values, 5); got != 22 {
		t.Errorf("knapsack() = %d, want 22", got)
	}
}

func TestMinDistance(t *testing.T) {
	if got := minDistance("horse", "ros"); got != 3 {
		t.Errorf("minDistance() = %d, want 3", got)
	}
}

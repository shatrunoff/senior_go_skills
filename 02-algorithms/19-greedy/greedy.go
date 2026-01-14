package greedy

// LeetCode 55: Jump Game
func canJump(nums []int) bool {
	maxReach := 0
	for i := 0; i < len(nums) && i <= maxReach; i++ {
		maxReach = max(maxReach, i+nums[i])
	}
	return maxReach >= len(nums)-1
}

// LeetCode 45: Jump Game II
func jump(nums []int) int {
	jumps, curEnd, curFar := 0, 0, 0
	for i := 0; i < len(nums)-1; i++ {
		curFar = max(curFar, i+nums[i])
		if i == curEnd {
			jumps++
			curEnd = curFar
		}
	}
	return jumps
}

// LeetCode 134: Gas Station
func canCompleteCircuit(gas []int, cost []int) int {
	total, tank, start := 0, 0, 0
	for i := 0; i < len(gas); i++ {
		diff := gas[i] - cost[i]
		total += diff
		tank += diff
		if tank < 0 {
			start = i + 1
			tank = 0
		}
	}
	if total < 0 {
		return -1
	}
	return start
}

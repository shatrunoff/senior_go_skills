package backtracking

// LeetCode 39: Combination Sum
// Time: O(n^(target/min)), Space: O(target/min)

func combinationSum(candidates []int, target int) [][]int {
	var res [][]int
	var backtrack func(start, remain int, path []int)

	backtrack = func(start, remain int, path []int) {
		if remain == 0 {
			tmp := make([]int, len(path))
			copy(tmp, path)
			res = append(res, tmp)
			return
		}

		for i := start; i < len(candidates); i++ {
			if candidates[i] > remain {
				continue
			}
			path = append(path, candidates[i])
			backtrack(i, remain-candidates[i], path) // i, не i+1 — можно повторять
			path = path[:len(path)-1]
		}
	}

	backtrack(0, target, []int{})
	return res
}

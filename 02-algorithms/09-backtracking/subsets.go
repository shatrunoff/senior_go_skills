package backtracking

// LeetCode 78: Subsets
// Time: O(n * 2^n), Space: O(n)

func subsets(nums []int) [][]int {
	var res [][]int
	var backtrack func(start int, path []int)

	backtrack = func(start int, path []int) {
		tmp := make([]int, len(path))
		copy(tmp, path)
		res = append(res, tmp)

		for i := start; i < len(nums); i++ {
			path = append(path, nums[i])
			backtrack(i+1, path)
			path = path[:len(path)-1]
		}
	}

	backtrack(0, []int{})
	return res
}

// LeetCode 90: Subsets II (с дубликатами)
func subsetsWithDup(nums []int) [][]int {
	var res [][]int
	var backtrack func(start int, path []int)

	// Сортируем для группировки дубликатов
	sort(nums)

	backtrack = func(start int, path []int) {
		tmp := make([]int, len(path))
		copy(tmp, path)
		res = append(res, tmp)

		for i := start; i < len(nums); i++ {
			if i > start && nums[i] == nums[i-1] {
				continue
			}
			path = append(path, nums[i])
			backtrack(i+1, path)
			path = path[:len(path)-1]
		}
	}

	backtrack(0, []int{})
	return res
}

func sort(nums []int) {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[j] < nums[i] {
				nums[i], nums[j] = nums[j], nums[i]
			}
		}
	}
}

package prefixsum

// LeetCode 304: Range Sum Query 2D - Immutable
// Time: O(1) query, O(mn) build

type NumMatrix struct {
	prefix [][]int
}

func ConstructorMatrix(matrix [][]int) NumMatrix {
	if len(matrix) == 0 {
		return NumMatrix{}
	}
	m, n := len(matrix), len(matrix[0])
	prefix := make([][]int, m+1)
	for i := range prefix {
		prefix[i] = make([]int, n+1)
	}

	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			prefix[i][j] = matrix[i-1][j-1] + prefix[i-1][j] + prefix[i][j-1] - prefix[i-1][j-1]
		}
	}
	return NumMatrix{prefix}
}

func (nm *NumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
	return nm.prefix[row2+1][col2+1] - nm.prefix[row1][col2+1] - nm.prefix[row2+1][col1] + nm.prefix[row1][col1]
}

// LeetCode 525: Contiguous Array
// Time: O(n), Space: O(n)

func findMaxLength(nums []int) int {
	// Заменяем 0 на -1, ищем подмассив с суммой 0
	prefixIndex := map[int]int{0: -1}
	sum := 0
	maxLen := 0

	for i, n := range nums {
		if n == 0 {
			sum--
		} else {
			sum++
		}

		if idx, ok := prefixIndex[sum]; ok {
			maxLen = max(maxLen, i-idx)
		} else {
			prefixIndex[sum] = i
		}
	}
	return maxLen
}

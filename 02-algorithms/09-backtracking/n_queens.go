package backtracking

// LeetCode 51: N-Queens
// Time: O(n!), Space: O(n)

func solveNQueens(n int) [][]string {
	var res [][]string
	board := make([][]byte, n)
	for i := range board {
		board[i] = make([]byte, n)
		for j := range board[i] {
			board[i][j] = '.'
		}
	}

	cols := make([]bool, n)
	diag1 := make([]bool, 2*n) // row - col + n
	diag2 := make([]bool, 2*n) // row + col

	var backtrack func(row int)
	backtrack = func(row int) {
		if row == n {
			solution := make([]string, n)
			for i := range board {
				solution[i] = string(board[i])
			}
			res = append(res, solution)
			return
		}

		for col := 0; col < n; col++ {
			d1, d2 := row-col+n, row+col
			if cols[col] || diag1[d1] || diag2[d2] {
				continue
			}

			board[row][col] = 'Q'
			cols[col], diag1[d1], diag2[d2] = true, true, true

			backtrack(row + 1)

			board[row][col] = '.'
			cols[col], diag1[d1], diag2[d2] = false, false, false
		}
	}

	backtrack(0)
	return res
}

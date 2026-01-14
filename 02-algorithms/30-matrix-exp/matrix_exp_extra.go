package matrixexp

// LeetCode 935: Knight Dialer
// Time: O(log n), Space: O(1)

func knightDialer(n int) int {
	if n == 1 {
		return 10
	}

	const mod = 1e9 + 7

	// Adjacency matrix for knight moves on phone pad
	// 0->4,6  1->6,8  2->7,9  3->4,8  4->0,3,9
	// 5->none 6->0,1,7 7->2,6  8->1,3  9->2,4
	m := Matrix{
		{0, 0, 0, 0, 1, 0, 1, 0, 0, 0}, // 0
		{0, 0, 0, 0, 0, 0, 1, 0, 1, 0}, // 1
		{0, 0, 0, 0, 0, 0, 0, 1, 0, 1}, // 2
		{0, 0, 0, 0, 1, 0, 0, 0, 1, 0}, // 3
		{1, 0, 0, 1, 0, 0, 0, 0, 0, 1}, // 4
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, // 5
		{1, 1, 0, 0, 0, 0, 0, 1, 0, 0}, // 6
		{0, 0, 1, 0, 0, 0, 1, 0, 0, 0}, // 7
		{0, 1, 0, 1, 0, 0, 0, 0, 0, 0}, // 8
		{0, 0, 1, 0, 1, 0, 0, 0, 0, 0}, // 9
	}

	result := matPow(m, n-1, int(mod))

	sum := 0
	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			sum = (sum + result[i][j]) % int(mod)
		}
	}
	return sum
}

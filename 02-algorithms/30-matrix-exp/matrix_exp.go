package matrixexp

// Matrix Exponentiation
// Time: O(k³ log n) where k is matrix size

type Matrix [][]int

func multiply(a, b Matrix, mod int) Matrix {
	n := len(a)
	c := make(Matrix, n)
	for i := range c {
		c[i] = make([]int, n)
	}

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			for k := 0; k < n; k++ {
				c[i][j] = (c[i][j] + a[i][k]*b[k][j]) % mod
			}
		}
	}
	return c
}

func matPow(m Matrix, n int, mod int) Matrix {
	size := len(m)
	result := make(Matrix, size)
	for i := range result {
		result[i] = make([]int, size)
		result[i][i] = 1 // identity matrix
	}

	for n > 0 {
		if n&1 == 1 {
			result = multiply(result, m, mod)
		}
		m = multiply(m, m, mod)
		n >>= 1
	}
	return result
}

// Fibonacci using matrix exponentiation
// Time: O(log n)
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}

	m := Matrix{{1, 1}, {1, 0}}
	result := matPow(m, n-1, 1<<62)
	return result[0][0]
}

// LeetCode 509: Fibonacci Number
func fib(n int) int {
	return fibonacci(n)
}

// LeetCode 70: Climbing Stairs (same as Fibonacci)
func climbStairs(n int) int {
	return fibonacci(n + 1)
}

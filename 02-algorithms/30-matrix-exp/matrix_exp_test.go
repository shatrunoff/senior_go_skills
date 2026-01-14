package matrixexp

import "testing"

func TestFibonacci(t *testing.T) {
	tests := []struct {
		n, want int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{10, 55},
		{20, 6765},
	}
	for _, tt := range tests {
		if got := fibonacci(tt.n); got != tt.want {
			t.Errorf("fibonacci(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}

func TestClimbStairs(t *testing.T) {
	if got := climbStairs(3); got != 3 {
		t.Errorf("climbStairs(3) = %d, want 3", got)
	}
	if got := climbStairs(5); got != 8 {
		t.Errorf("climbStairs(5) = %d, want 8", got)
	}
}

func TestKnightDialer(t *testing.T) {
	if got := knightDialer(1); got != 10 {
		t.Errorf("knightDialer(1) = %d, want 10", got)
	}
	if got := knightDialer(2); got != 20 {
		t.Errorf("knightDialer(2) = %d, want 20", got)
	}
}

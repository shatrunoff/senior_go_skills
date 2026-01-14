package stack

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"()", true},
		{"()[]{}", true},
		{"(]", false},
		{"([)]", false},
		{"{[]}", true},
	}
	for _, tt := range tests {
		if got := isValid(tt.s); got != tt.want {
			t.Errorf("isValid(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestMinStack(t *testing.T) {
	s := Constructor()
	s.Push(-2)
	s.Push(0)
	s.Push(-3)
	if s.GetMin() != -3 {
		t.Errorf("GetMin() = %d, want -3", s.GetMin())
	}
	s.Pop()
	if s.Top() != 0 {
		t.Errorf("Top() = %d, want 0", s.Top())
	}
	if s.GetMin() != -2 {
		t.Errorf("GetMin() = %d, want -2", s.GetMin())
	}
}

func TestDailyTemperatures(t *testing.T) {
	temps := []int{73, 74, 75, 71, 69, 72, 76, 73}
	want := []int{1, 1, 4, 2, 1, 1, 0, 0}
	got := dailyTemperatures(temps)
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestEvalRPN(t *testing.T) {
	tokens := []string{"2", "1", "+", "3", "*"}
	if got := evalRPN(tokens); got != 9 {
		t.Errorf("evalRPN() = %d, want 9", got)
	}
}

func TestLargestRectangleArea(t *testing.T) {
	heights := []int{2, 1, 5, 6, 2, 3}
	if got := largestRectangleArea(heights); got != 10 {
		t.Errorf("largestRectangleArea() = %d, want 10", got)
	}
}

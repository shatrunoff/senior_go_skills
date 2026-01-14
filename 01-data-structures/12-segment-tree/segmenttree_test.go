package segmenttree

import "testing"

func TestNumArray(t *testing.T) {
	na := Constructor([]int{1, 3, 5})
	if got := na.SumRange(0, 2); got != 9 {
		t.Errorf("SumRange(0,2) = %d, want 9", got)
	}
	na.Update(1, 2)
	if got := na.SumRange(0, 2); got != 8 {
		t.Errorf("SumRange(0,2) = %d, want 8", got)
	}
}

func TestCountSmaller(t *testing.T) {
	nums := []int{5, 2, 6, 1}
	want := []int{2, 1, 1, 0}
	got := countSmaller(nums)
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

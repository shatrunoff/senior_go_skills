package boyermoore

import "testing"

func TestMajorityElement(t *testing.T) {
	nums := []int{3, 2, 3}
	if got := majorityElement(nums); got != 3 {
		t.Errorf("majorityElement() = %d, want 3", got)
	}
}

func TestMajorityElementII(t *testing.T) {
	nums := []int{3, 2, 3}
	got := majorityElementII(nums)
	if len(got) != 1 || got[0] != 3 {
		t.Errorf("majorityElementII() = %v, want [3]", got)
	}

	nums = []int{1, 2}
	got = majorityElementII(nums)
	if len(got) != 2 {
		t.Errorf("majorityElementII() = %v, want [1,2]", got)
	}
}

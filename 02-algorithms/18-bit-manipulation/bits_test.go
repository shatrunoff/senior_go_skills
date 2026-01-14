package bitmanipulation

import "testing"

func TestSingleNumber(t *testing.T) {
	nums := []int{2, 2, 1}
	if got := singleNumber(nums); got != 1 {
		t.Errorf("singleNumber() = %d, want 1", got)
	}
}

func TestHammingWeight(t *testing.T) {
	if got := hammingWeight(11); got != 3 {
		t.Errorf("hammingWeight(11) = %d, want 3", got)
	}
}

func TestCountBits(t *testing.T) {
	got := countBits(5)
	want := []int{0, 1, 1, 2, 1, 2}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestMissingNumber(t *testing.T) {
	nums := []int{3, 0, 1}
	if got := missingNumber(nums); got != 2 {
		t.Errorf("missingNumber() = %d, want 2", got)
	}
}

func TestGetSum(t *testing.T) {
	if got := getSum(1, 2); got != 3 {
		t.Errorf("getSum(1,2) = %d, want 3", got)
	}
}

func TestIsPowerOfTwo(t *testing.T) {
	if !isPowerOfTwo(16) {
		t.Error("16 should be power of two")
	}
	if isPowerOfTwo(3) {
		t.Error("3 should not be power of two")
	}
}

func TestReverseBits(t *testing.T) {
	// 43261596 -> 964176192
	if got := reverseBits(43261596); got != 964176192 {
		t.Errorf("reverseBits() = %d, want 964176192", got)
	}
}

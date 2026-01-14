package reservoir

import "testing"

func TestSolution(t *testing.T) {
	head := &ListNode{1, &ListNode{2, &ListNode{Val: 3}}}
	s := Constructor(head)

	// Статистический тест: каждое значение должно появляться примерно 1/3 раз
	counts := make(map[int]int)
	for i := 0; i < 3000; i++ {
		counts[s.GetRandom()]++
	}

	for v := 1; v <= 3; v++ {
		if counts[v] < 800 || counts[v] > 1200 {
			t.Errorf("value %d appeared %d times, expected ~1000", v, counts[v])
		}
	}
}

func TestSolution398(t *testing.T) {
	nums := []int{1, 2, 3, 3, 3}
	s := Constructor398(nums)

	// Pick должен возвращать индекс элемента со значением target
	for i := 0; i < 100; i++ {
		idx := s.Pick(3)
		if nums[idx] != 3 {
			t.Errorf("Pick(3) returned index %d with value %d", idx, nums[idx])
		}
	}
}

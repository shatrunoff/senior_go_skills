package mergesort

import "testing"

func TestSortArray(t *testing.T) {
	nums := []int{5, 2, 3, 1}
	got := sortArray(nums)
	want := []int{1, 2, 3, 5}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestSortList(t *testing.T) {
	head := &ListNode{4, &ListNode{2, &ListNode{1, &ListNode{Val: 3}}}}
	sorted := sortList(head)
	want := []int{1, 2, 3, 4}
	for _, v := range want {
		if sorted == nil || sorted.Val != v {
			t.Errorf("list not sorted correctly")
			break
		}
		sorted = sorted.Next
	}
}

func TestCountSmaller(t *testing.T) {
	nums := []int{5, 2, 6, 1}
	got := countSmaller(nums)
	want := []int{2, 1, 1, 0}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

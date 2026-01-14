package floydcycle

import "testing"

func TestHasCycle(t *testing.T) {
	// Без цикла
	head := &ListNode{1, &ListNode{2, &ListNode{Val: 3}}}
	if hasCycle(head) {
		t.Error("expected no cycle")
	}

	// С циклом
	head = &ListNode{Val: 1}
	head.Next = &ListNode{Val: 2}
	head.Next.Next = head
	if !hasCycle(head) {
		t.Error("expected cycle")
	}
}

func TestFindDuplicate(t *testing.T) {
	nums := []int{1, 3, 4, 2, 2}
	if got := findDuplicate(nums); got != 2 {
		t.Errorf("findDuplicate() = %d, want 2", got)
	}
}

func TestIsHappy(t *testing.T) {
	if !isHappy(19) {
		t.Error("19 should be happy")
	}
	if isHappy(2) {
		t.Error("2 should not be happy")
	}
}

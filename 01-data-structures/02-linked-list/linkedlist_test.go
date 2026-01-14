package linkedlist

import "testing"

func makeList(vals []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

func listToSlice(head *ListNode) []int {
	var res []int
	for head != nil {
		res = append(res, head.Val)
		head = head.Next
	}
	return res
}

func TestReverseList(t *testing.T) {
	head := makeList([]int{1, 2, 3, 4, 5})
	got := listToSlice(reverseList(head))
	want := []int{5, 4, 3, 2, 1}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestMergeTwoLists(t *testing.T) {
	l1 := makeList([]int{1, 2, 4})
	l2 := makeList([]int{1, 3, 4})
	got := listToSlice(mergeTwoLists(l1, l2))
	want := []int{1, 1, 2, 3, 4, 4}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestHasCycle(t *testing.T) {
	// Без цикла
	head := makeList([]int{1, 2, 3})
	if hasCycle(head) {
		t.Error("expected no cycle")
	}

	// С циклом
	head = makeList([]int{1, 2, 3})
	head.Next.Next.Next = head.Next
	if !hasCycle(head) {
		t.Error("expected cycle")
	}
}

func TestRemoveNthFromEnd(t *testing.T) {
	head := makeList([]int{1, 2, 3, 4, 5})
	got := listToSlice(removeNthFromEnd(head, 2))
	want := []int{1, 2, 3, 5}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

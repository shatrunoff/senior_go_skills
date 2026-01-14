package linkedlist

// LeetCode 19: Remove Nth Node From End of List
// Time: O(n), Space: O(1)

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := &ListNode{Next: head}
	slow, fast := dummy, dummy

	// Сдвигаем fast на n+1 позиций
	for i := 0; i <= n; i++ {
		fast = fast.Next
	}

	// Двигаем оба пока fast не дойдёт до конца
	for fast != nil {
		slow = slow.Next
		fast = fast.Next
	}

	slow.Next = slow.Next.Next
	return dummy.Next
}

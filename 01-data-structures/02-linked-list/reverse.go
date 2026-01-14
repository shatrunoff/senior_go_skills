package linkedlist

type ListNode struct {
	Val  int
	Next *ListNode
}

// LeetCode 206: Reverse Linked List
// Time: O(n), Space: O(1)

func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	for head != nil {
		head.Next, prev, head = prev, head, head.Next
	}
	return prev
}

// Рекурсивная версия
func reverseListRecursive(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	newHead := reverseListRecursive(head.Next)
	head.Next.Next = head
	head.Next = nil
	return newHead
}

package linkedlist

// LeetCode 143: Reorder List
// L0 → L1 → ... → Ln-1 → Ln  =>  L0 → Ln → L1 → Ln-1 → L2 → Ln-2 → ...
// Time: O(n), Space: O(1)

func reorderList(head *ListNode) {
	if head == nil || head.Next == nil {
		return
	}

	// 1. Найти середину
	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	// 2. Развернуть вторую половину
	second := slow.Next
	slow.Next = nil
	var prev *ListNode
	for second != nil {
		second.Next, prev, second = prev, second, second.Next
	}

	// 3. Merge две половины
	first := head
	for prev != nil {
		tmp1, tmp2 := first.Next, prev.Next
		first.Next = prev
		prev.Next = tmp1
		first, prev = tmp1, tmp2
	}
}

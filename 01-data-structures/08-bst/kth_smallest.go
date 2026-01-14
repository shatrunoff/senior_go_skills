package bst

// LeetCode 230: Kth Smallest Element in a BST
// Inorder traversal
// Time: O(H + k), Space: O(H)

func kthSmallest(root *TreeNode, k int) int {
	stack := []*TreeNode{}
	cur := root

	for cur != nil || len(stack) > 0 {
		for cur != nil {
			stack = append(stack, cur)
			cur = cur.Left
		}
		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		k--
		if k == 0 {
			return cur.Val
		}
		cur = cur.Right
	}
	return -1
}

package binarytree

// LeetCode 104: Maximum Depth of Binary Tree
// Time: O(n), Space: O(h)

func maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	return 1 + max(maxDepth(root.Left), maxDepth(root.Right))
}

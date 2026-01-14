package lca

// LeetCode 1123: Lowest Common Ancestor of Deepest Leaves
// Time: O(n), Space: O(h)

func lcaDeepestLeaves(root *TreeNode) *TreeNode {
	_, node := dfs(root)
	return node
}

func dfs(node *TreeNode) (int, *TreeNode) {
	if node == nil {
		return 0, nil
	}

	leftDepth, leftLCA := dfs(node.Left)
	rightDepth, rightLCA := dfs(node.Right)

	if leftDepth > rightDepth {
		return leftDepth + 1, leftLCA
	}
	if rightDepth > leftDepth {
		return rightDepth + 1, rightLCA
	}
	return leftDepth + 1, node
}

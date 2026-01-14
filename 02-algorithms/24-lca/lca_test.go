package lca

import "testing"

func TestLowestCommonAncestor(t *testing.T) {
	//       3
	//      / \
	//     5   1
	//    / \
	//   6   2
	root := &TreeNode{Val: 3}
	root.Left = &TreeNode{Val: 5}
	root.Right = &TreeNode{Val: 1}
	root.Left.Left = &TreeNode{Val: 6}
	root.Left.Right = &TreeNode{Val: 2}

	p := root.Left       // 5
	q := root.Left.Right // 2

	got := lowestCommonAncestor(root, p, q)
	if got.Val != 5 {
		t.Errorf("LCA = %d, want 5", got.Val)
	}
}

func TestLowestCommonAncestorBST(t *testing.T) {
	//       6
	//      / \
	//     2   8
	//    / \
	//   0   4
	root := &TreeNode{Val: 6}
	root.Left = &TreeNode{Val: 2}
	root.Right = &TreeNode{Val: 8}
	root.Left.Left = &TreeNode{Val: 0}
	root.Left.Right = &TreeNode{Val: 4}

	p := root.Left      // 2
	q := root.Left.Right // 4

	got := lowestCommonAncestorBST(root, p, q)
	if got.Val != 2 {
		t.Errorf("LCA = %d, want 2", got.Val)
	}
}

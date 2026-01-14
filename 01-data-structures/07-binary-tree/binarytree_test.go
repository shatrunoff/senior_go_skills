package binarytree

import "testing"

func TestInvertTree(t *testing.T) {
	root := &TreeNode{4,
		&TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}},
		&TreeNode{7, &TreeNode{Val: 6}, &TreeNode{Val: 9}},
	}
	inverted := invertTree(root)
	if inverted.Left.Val != 7 || inverted.Right.Val != 2 {
		t.Error("tree not inverted correctly")
	}
}

func TestMaxDepth(t *testing.T) {
	root := &TreeNode{3,
		&TreeNode{Val: 9},
		&TreeNode{20, &TreeNode{Val: 15}, &TreeNode{Val: 7}},
	}
	if got := maxDepth(root); got != 3 {
		t.Errorf("maxDepth() = %d, want 3", got)
	}
}

func TestIsSameTree(t *testing.T) {
	p := &TreeNode{1, &TreeNode{Val: 2}, &TreeNode{Val: 3}}
	q := &TreeNode{1, &TreeNode{Val: 2}, &TreeNode{Val: 3}}
	if !isSameTree(p, q) {
		t.Error("trees should be same")
	}
}

func TestLevelOrder(t *testing.T) {
	root := &TreeNode{3,
		&TreeNode{Val: 9},
		&TreeNode{20, &TreeNode{Val: 15}, &TreeNode{Val: 7}},
	}
	got := levelOrder(root)
	if len(got) != 3 || got[0][0] != 3 {
		t.Errorf("levelOrder() = %v", got)
	}
}

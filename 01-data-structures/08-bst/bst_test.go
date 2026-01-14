package bst

import "testing"

func TestIsValidBST(t *testing.T) {
	valid := &TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}}
	if !isValidBST(valid) {
		t.Error("should be valid BST")
	}

	invalid := &TreeNode{5, &TreeNode{Val: 1}, &TreeNode{4, &TreeNode{Val: 3}, &TreeNode{Val: 6}}}
	if isValidBST(invalid) {
		t.Error("should be invalid BST")
	}
}

func TestKthSmallest(t *testing.T) {
	root := &TreeNode{3, &TreeNode{1, nil, &TreeNode{Val: 2}}, &TreeNode{Val: 4}}
	if got := kthSmallest(root, 1); got != 1 {
		t.Errorf("kthSmallest() = %d, want 1", got)
	}
}

func TestBSTIterator(t *testing.T) {
	root := &TreeNode{7, &TreeNode{Val: 3}, &TreeNode{15, &TreeNode{Val: 9}, &TreeNode{Val: 20}}}
	it := Constructor(root)
	expected := []int{3, 7, 9, 15, 20}
	for _, want := range expected {
		if !it.HasNext() {
			t.Error("should have next")
		}
		if got := it.Next(); got != want {
			t.Errorf("Next() = %d, want %d", got, want)
		}
	}
}

func TestSortedArrayToBST(t *testing.T) {
	nums := []int{-10, -3, 0, 5, 9}
	root := sortedArrayToBST(nums)
	if root.Val != 0 {
		t.Errorf("root.Val = %d, want 0", root.Val)
	}
}

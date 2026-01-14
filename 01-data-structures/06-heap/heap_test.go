package heap

import "testing"

func TestFindKthLargest(t *testing.T) {
	nums := []int{3, 2, 1, 5, 6, 4}
	if got := findKthLargest(nums, 2); got != 5 {
		t.Errorf("findKthLargest() = %d, want 5", got)
	}
}

func TestMergeKLists(t *testing.T) {
	// [[1,4,5],[1,3,4],[2,6]]
	l1 := &ListNode{1, &ListNode{4, &ListNode{Val: 5}}}
	l2 := &ListNode{1, &ListNode{3, &ListNode{Val: 4}}}
	l3 := &ListNode{2, &ListNode{Val: 6}}

	result := mergeKLists([]*ListNode{l1, l2, l3})
	expected := []int{1, 1, 2, 3, 4, 4, 5, 6}

	for i, v := range expected {
		if result == nil || result.Val != v {
			t.Errorf("position %d: got %v, want %d", i, result, v)
			break
		}
		result = result.Next
	}
}

func TestMedianFinder(t *testing.T) {
	mf := ConstructorMedian()
	mf.AddNum(1)
	mf.AddNum(2)
	if got := mf.FindMedian(); got != 1.5 {
		t.Errorf("FindMedian() = %f, want 1.5", got)
	}
	mf.AddNum(3)
	if got := mf.FindMedian(); got != 2.0 {
		t.Errorf("FindMedian() = %f, want 2.0", got)
	}
}

func TestLeastInterval(t *testing.T) {
	tasks := []byte{'A', 'A', 'A', 'B', 'B', 'B'}
	if got := leastInterval(tasks, 2); got != 8 {
		t.Errorf("leastInterval() = %d, want 8", got)
	}
}

func TestTopKFrequentWords(t *testing.T) {
	words := []string{"i", "love", "leetcode", "i", "love", "coding"}
	got := topKFrequentWords(words, 2)
	want := []string{"i", "love"}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

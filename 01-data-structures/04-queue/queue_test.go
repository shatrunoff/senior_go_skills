package queue

import "testing"

func TestMyQueue(t *testing.T) {
	q := Constructor()
	q.Push(1)
	q.Push(2)
	if q.Peek() != 1 {
		t.Errorf("Peek() = %d, want 1", q.Peek())
	}
	if q.Pop() != 1 {
		t.Error("Pop() should return 1")
	}
	if q.Empty() {
		t.Error("should not be empty")
	}
}

func TestCircularQueue(t *testing.T) {
	q := ConstructorCircular(3)
	if !q.EnQueue(1) || !q.EnQueue(2) || !q.EnQueue(3) {
		t.Error("EnQueue failed")
	}
	if q.EnQueue(4) {
		t.Error("should be full")
	}
	if q.Rear() != 3 {
		t.Errorf("Rear() = %d, want 3", q.Rear())
	}
	if !q.DeQueue() {
		t.Error("DeQueue failed")
	}
	if !q.EnQueue(4) {
		t.Error("EnQueue should succeed after DeQueue")
	}
}

func TestMaxSlidingWindow(t *testing.T) {
	nums := []int{1, 3, -1, -3, 5, 3, 6, 7}
	want := []int{3, 3, 5, 5, 6, 7}
	got := maxSlidingWindow(nums, 3)
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

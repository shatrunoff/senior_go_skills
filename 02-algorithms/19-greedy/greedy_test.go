package greedy

import "testing"

func TestCanJump(t *testing.T) {
	if !canJump([]int{2, 3, 1, 1, 4}) {
		t.Error("should be able to jump")
	}
	if canJump([]int{3, 2, 1, 0, 4}) {
		t.Error("should not be able to jump")
	}
}

func TestJump(t *testing.T) {
	if got := jump([]int{2, 3, 1, 1, 4}); got != 2 {
		t.Errorf("jump() = %d, want 2", got)
	}
}

func TestCanCompleteCircuit(t *testing.T) {
	gas := []int{1, 2, 3, 4, 5}
	cost := []int{3, 4, 5, 1, 2}
	if got := canCompleteCircuit(gas, cost); got != 3 {
		t.Errorf("canCompleteCircuit() = %d, want 3", got)
	}
}

func TestEraseOverlapIntervals(t *testing.T) {
	intervals := [][]int{{1, 2}, {2, 3}, {3, 4}, {1, 3}}
	if got := eraseOverlapIntervals(intervals); got != 1 {
		t.Errorf("eraseOverlapIntervals() = %d, want 1", got)
	}
}

func TestMerge(t *testing.T) {
	intervals := [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}
	got := merge(intervals)
	if len(got) != 3 {
		t.Errorf("expected 3 intervals, got %d", len(got))
	}
}

func TestMinMeetingRooms(t *testing.T) {
	intervals := [][]int{{0, 30}, {5, 10}, {15, 20}}
	if got := minMeetingRooms(intervals); got != 2 {
		t.Errorf("minMeetingRooms() = %d, want 2", got)
	}
}

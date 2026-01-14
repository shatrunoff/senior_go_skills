package toposort

import "testing"

func TestCanFinish(t *testing.T) {
	if !canFinish(2, [][]int{{1, 0}}) {
		t.Error("should be able to finish")
	}
	if canFinish(2, [][]int{{1, 0}, {0, 1}}) {
		t.Error("should not be able to finish")
	}
}

func TestFindOrder(t *testing.T) {
	order := findOrder(4, [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}})
	if order == nil || len(order) != 4 {
		t.Errorf("expected valid order, got %v", order)
	}
}

func TestAlienOrder(t *testing.T) {
	words := []string{"wrt", "wrf", "er", "ett", "rftt"}
	got := alienOrder(words)
	if got != "wertf" {
		t.Errorf("alienOrder() = %q, want wertf", got)
	}
}

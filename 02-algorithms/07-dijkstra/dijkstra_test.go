package dijkstra

import "testing"

func TestNetworkDelayTime(t *testing.T) {
	times := [][]int{{2, 1, 1}, {2, 3, 1}, {3, 4, 1}}
	if got := networkDelayTime(times, 4, 2); got != 2 {
		t.Errorf("networkDelayTime() = %d, want 2", got)
	}
}

func TestMinimumEffortPath(t *testing.T) {
	heights := [][]int{{1, 2, 2}, {3, 8, 2}, {5, 3, 5}}
	if got := minimumEffortPath(heights); got != 2 {
		t.Errorf("minimumEffortPath() = %d, want 2", got)
	}
}

func TestFindCheapestPrice(t *testing.T) {
	flights := [][]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}}
	if got := findCheapestPrice(3, flights, 0, 2, 1); got != 200 {
		t.Errorf("findCheapestPrice() = %d, want 200", got)
	}
}

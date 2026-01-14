package bellmanford

import "testing"

func TestBellmanFord(t *testing.T) {
	edges := [][]int{{0, 1, 4}, {0, 2, 5}, {1, 2, -3}}
	dist, hasCycle := bellmanFord(3, edges, 0)
	if hasCycle {
		t.Error("should not have negative cycle")
	}
	if dist[2] != 1 {
		t.Errorf("dist[2] = %d, want 1", dist[2])
	}
}

func TestFindCheapestPrice(t *testing.T) {
	flights := [][]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}}
	if got := findCheapestPrice(3, flights, 0, 2, 1); got != 200 {
		t.Errorf("findCheapestPrice() = %d, want 200", got)
	}
}

func TestNetworkDelayTime(t *testing.T) {
	times := [][]int{{2, 1, 1}, {2, 3, 1}, {3, 4, 1}}
	if got := networkDelayTime(times, 4, 2); got != 2 {
		t.Errorf("networkDelayTime() = %d, want 2", got)
	}
}

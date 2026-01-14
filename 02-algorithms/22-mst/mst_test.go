package mst

import "testing"

func TestKruskal(t *testing.T) {
	edges := [][]int{{0, 1, 1}, {1, 2, 2}, {0, 2, 3}}
	if got := kruskal(3, edges); got != 3 {
		t.Errorf("kruskal() = %d, want 3", got)
	}
}

func TestPrim(t *testing.T) {
	edges := [][]int{{0, 1, 1}, {1, 2, 2}, {0, 2, 3}}
	if got := prim(3, edges); got != 3 {
		t.Errorf("prim() = %d, want 3", got)
	}
}

func TestMinCostConnectPoints(t *testing.T) {
	points := [][]int{{0, 0}, {2, 2}, {3, 10}, {5, 2}, {7, 0}}
	if got := minCostConnectPoints(points); got != 20 {
		t.Errorf("minCostConnectPoints() = %d, want 20", got)
	}
}

package tarjan

import "testing"

func TestCriticalConnections(t *testing.T) {
	connections := [][]int{{0, 1}, {1, 2}, {2, 0}, {1, 3}}
	got := criticalConnections(4, connections)
	if len(got) != 1 {
		t.Errorf("expected 1 bridge, got %d", len(got))
	}
	// Bridge should be [1,3] or [3,1]
	if !((got[0][0] == 1 && got[0][1] == 3) || (got[0][0] == 3 && got[0][1] == 1)) {
		t.Errorf("expected bridge [1,3], got %v", got[0])
	}
}

func TestNoBridges(t *testing.T) {
	// Complete graph K4 has no bridges
	connections := [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 2}, {1, 3}, {2, 3}}
	got := criticalConnections(4, connections)
	if len(got) != 0 {
		t.Errorf("expected 0 bridges, got %d", len(got))
	}
}

package unionfind

import "testing"

func TestUnionFind(t *testing.T) {
	uf := NewUnionFind(5)
	uf.Union(0, 1)
	uf.Union(2, 3)

	if !uf.Connected(0, 1) {
		t.Error("0 and 1 should be connected")
	}
	if uf.Connected(0, 2) {
		t.Error("0 and 2 should not be connected")
	}
	if uf.Count() != 3 {
		t.Errorf("Count() = %d, want 3", uf.Count())
	}
}

func TestCountComponents(t *testing.T) {
	edges := [][]int{{0, 1}, {1, 2}, {3, 4}}
	if got := countComponents(5, edges); got != 2 {
		t.Errorf("countComponents() = %d, want 2", got)
	}
}

func TestFindRedundantConnection(t *testing.T) {
	edges := [][]int{{1, 2}, {1, 3}, {2, 3}}
	got := findRedundantConnection(edges)
	if got[0] != 2 || got[1] != 3 {
		t.Errorf("got %v, want [2,3]", got)
	}
}

func TestAccountsMerge(t *testing.T) {
	accounts := [][]string{
		{"John", "johnsmith@mail.com", "john_newyork@mail.com"},
		{"John", "johnsmith@mail.com", "john00@mail.com"},
		{"Mary", "mary@mail.com"},
		{"John", "johnnybravo@mail.com"},
	}
	got := accountsMerge(accounts)
	if len(got) != 3 {
		t.Errorf("expected 3 accounts, got %d", len(got))
	}
}

package rabinkarp

import "testing"

func TestRabinKarp(t *testing.T) {
	if got := rabinKarp("hello", "ll"); got != 2 {
		t.Errorf("rabinKarp() = %d, want 2", got)
	}
	if got := rabinKarp("aaaaa", "bba"); got != -1 {
		t.Errorf("rabinKarp() = %d, want -1", got)
	}
}

func TestFindRepeatedDnaSequences(t *testing.T) {
	s := "AAAAACCCCCAAAAACCCCCCAAAAAGGGTTT"
	got := findRepeatedDnaSequences(s)
	if len(got) != 2 {
		t.Errorf("expected 2 sequences, got %d", len(got))
	}
}

func TestLongestDupSubstring(t *testing.T) {
	if got := longestDupSubstring("banana"); got != "ana" {
		t.Errorf("longestDupSubstring() = %q, want ana", got)
	}
}

package trie

import "testing"

func TestTrie(t *testing.T) {
	trie := Constructor()
	trie.Insert("apple")

	if !trie.Search("apple") {
		t.Error("should find apple")
	}
	if trie.Search("app") {
		t.Error("should not find app")
	}
	if !trie.StartsWith("app") {
		t.Error("should start with app")
	}

	trie.Insert("app")
	if !trie.Search("app") {
		t.Error("should find app after insert")
	}
}

func TestFindWords(t *testing.T) {
	board := [][]byte{
		{'o', 'a', 'a', 'n'},
		{'e', 't', 'a', 'e'},
		{'i', 'h', 'k', 'r'},
		{'i', 'f', 'l', 'v'},
	}
	words := []string{"oath", "pea", "eat", "rain"}
	got := findWords(board, words)
	if len(got) != 2 {
		t.Errorf("expected 2 words, got %d: %v", len(got), got)
	}
}

func TestWordDictionary(t *testing.T) {
	wd := ConstructorDict()
	wd.AddWord("bad")
	wd.AddWord("dad")
	wd.AddWord("mad")

	if wd.Search("pad") {
		t.Error("should not find pad")
	}
	if !wd.Search("bad") {
		t.Error("should find bad")
	}
	if !wd.Search(".ad") {
		t.Error("should find .ad")
	}
	if !wd.Search("b..") {
		t.Error("should find b..")
	}
}

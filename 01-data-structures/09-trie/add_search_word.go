package trie

// LeetCode 211: Design Add and Search Words Data Structure
// Trie with wildcard support

type WordDictionary struct {
	children [26]*WordDictionary
	isEnd    bool
}

func ConstructorDict() WordDictionary {
	return WordDictionary{}
}

func (wd *WordDictionary) AddWord(word string) {
	node := wd
	for _, c := range word {
		i := c - 'a'
		if node.children[i] == nil {
			node.children[i] = &WordDictionary{}
		}
		node = node.children[i]
	}
	node.isEnd = true
}

func (wd *WordDictionary) Search(word string) bool {
	return wd.searchFrom(word, 0)
}

func (wd *WordDictionary) searchFrom(word string, idx int) bool {
	node := wd
	for i := idx; i < len(word); i++ {
		c := word[i]
		if c == '.' {
			for _, child := range node.children {
				if child != nil && child.searchFrom(word, i+1) {
					return true
				}
			}
			return false
		}
		if node.children[c-'a'] == nil {
			return false
		}
		node = node.children[c-'a']
	}
	return node.isEnd
}

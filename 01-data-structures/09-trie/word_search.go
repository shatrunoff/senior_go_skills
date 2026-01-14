package trie

// LeetCode 212: Word Search II
// Trie + DFS backtracking
// Time: O(m*n*4^L), Space: O(sum of word lengths)

func findWords(board [][]byte, words []string) []string {
	trie := &TrieNode{}
	for _, w := range words {
		trie.insert(w)
	}

	m, n := len(board), len(board[0])
	var res []string
	seen := make(map[string]bool)

	var dfs func(i, j int, node *TrieNode, path []byte)
	dfs = func(i, j int, node *TrieNode, path []byte) {
		if i < 0 || i >= m || j < 0 || j >= n || board[i][j] == '#' {
			return
		}

		c := board[i][j]
		child := node.children[c-'a']
		if child == nil {
			return
		}

		path = append(path, c)
		if child.word != "" && !seen[child.word] {
			res = append(res, child.word)
			seen[child.word] = true
		}

		board[i][j] = '#'
		dfs(i+1, j, child, path)
		dfs(i-1, j, child, path)
		dfs(i, j+1, child, path)
		dfs(i, j-1, child, path)
		board[i][j] = c
	}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			dfs(i, j, trie, nil)
		}
	}
	return res
}

type TrieNode struct {
	children [26]*TrieNode
	word     string
}

func (t *TrieNode) insert(word string) {
	node := t
	for _, c := range word {
		i := c - 'a'
		if node.children[i] == nil {
			node.children[i] = &TrieNode{}
		}
		node = node.children[i]
	}
	node.word = word
}

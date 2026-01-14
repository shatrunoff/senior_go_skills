package bfs

// LeetCode 127: Word Ladder
// BFS для кратчайшего пути
// Time: O(n * m²), Space: O(n * m)

func ladderLength(beginWord string, endWord string, wordList []string) int {
	wordSet := make(map[string]bool)
	for _, w := range wordList {
		wordSet[w] = true
	}

	if !wordSet[endWord] {
		return 0
	}

	queue := []string{beginWord}
	visited := map[string]bool{beginWord: true}
	level := 1

	for len(queue) > 0 {
		size := len(queue)
		for i := 0; i < size; i++ {
			word := queue[0]
			queue = queue[1:]

			if word == endWord {
				return level
			}

			// Пробуем все возможные замены
			for j := 0; j < len(word); j++ {
				for c := byte('a'); c <= 'z'; c++ {
					if c == word[j] {
						continue
					}
					newWord := word[:j] + string(c) + word[j+1:]
					if wordSet[newWord] && !visited[newWord] {
						visited[newWord] = true
						queue = append(queue, newWord)
					}
				}
			}
		}
		level++
	}
	return 0
}

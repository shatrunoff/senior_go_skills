package toposort

// LeetCode 269: Alien Dictionary
// Time: O(C), Space: O(1) где C = total length of all words

func alienOrder(words []string) string {
	graph := make(map[byte][]byte)
	indegree := make(map[byte]int)

	// Инициализируем все буквы
	for _, w := range words {
		for i := 0; i < len(w); i++ {
			indegree[w[i]] = 0
		}
	}

	// Строим граф
	for i := 0; i < len(words)-1; i++ {
		w1, w2 := words[i], words[i+1]
		minLen := min(len(w1), len(w2))

		// Проверка на невалидный порядок
		if len(w1) > len(w2) && w1[:minLen] == w2[:minLen] {
			return ""
		}

		for j := 0; j < minLen; j++ {
			if w1[j] != w2[j] {
				graph[w1[j]] = append(graph[w1[j]], w2[j])
				indegree[w2[j]]++
				break
			}
		}
	}

	// Topological sort
	queue := []byte{}
	for c, d := range indegree {
		if d == 0 {
			queue = append(queue, c)
		}
	}

	result := []byte{}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		result = append(result, c)

		for _, next := range graph[c] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(result) != len(indegree) {
		return ""
	}
	return string(result)
}

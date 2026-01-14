package unionfind

import "sort"

// LeetCode 721: Accounts Merge
// Time: O(n * k * α(nk)), Space: O(nk)

func accountsMerge(accounts [][]string) [][]string {
	emailToID := make(map[string]int)
	emailToName := make(map[string]string)
	id := 0

	// Присваиваем ID каждому email
	for _, acc := range accounts {
		name := acc[0]
		for i := 1; i < len(acc); i++ {
			email := acc[i]
			if _, ok := emailToID[email]; !ok {
				emailToID[email] = id
				id++
			}
			emailToName[email] = name
		}
	}

	uf := NewUnionFind(id)

	// Объединяем emails одного аккаунта
	for _, acc := range accounts {
		firstID := emailToID[acc[1]]
		for i := 2; i < len(acc); i++ {
			uf.Union(firstID, emailToID[acc[i]])
		}
	}

	// Группируем по root
	groups := make(map[int][]string)
	for email, id := range emailToID {
		root := uf.Find(id)
		groups[root] = append(groups[root], email)
	}

	// Формируем результат
	var res [][]string
	for _, emails := range groups {
		sort.Strings(emails)
		name := emailToName[emails[0]]
		res = append(res, append([]string{name}, emails...))
	}
	return res
}

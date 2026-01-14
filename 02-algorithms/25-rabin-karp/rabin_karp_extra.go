package rabinkarp

// LeetCode 1044: Longest Duplicate Substring
// Binary search + Rabin-Karp
// Time: O(n log n), Space: O(n)

func longestDupSubstring(s string) string {
	n := len(s)
	lo, hi := 1, n-1
	result := ""

	for lo <= hi {
		mid := lo + (hi-lo)/2
		dup := findDuplicate(s, mid)
		if dup != "" {
			result = dup
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return result
}

func findDuplicate(s string, length int) string {
	const base = 26
	const mod = 1<<63 - 1

	// Compute hash of first window
	h := uint64(0)
	power := uint64(1)
	for i := 0; i < length; i++ {
		h = (h*base + uint64(s[i]-'a')) % mod
		if i < length-1 {
			power = (power * base) % mod
		}
	}

	seen := map[uint64][]int{h: {0}}

	for i := 1; i <= len(s)-length; i++ {
		// Roll hash
		h = (h - uint64(s[i-1]-'a')*power%mod + mod) % mod
		h = (h*base + uint64(s[i+length-1]-'a')) % mod

		if indices, ok := seen[h]; ok {
			cur := s[i : i+length]
			for _, idx := range indices {
				if s[idx:idx+length] == cur {
					return cur
				}
			}
		}
		seen[h] = append(seen[h], i)
	}
	return ""
}

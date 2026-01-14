package heap

import (
	"container/heap"
	"sort"
)

// LeetCode 692: Top K Frequent Words
// Time: O(n log k), Space: O(n)

type WordFreq struct {
	word string
	freq int
}

type WordHeap []WordFreq

func (h WordHeap) Len() int { return len(h) }
func (h WordHeap) Less(i, j int) bool {
	if h[i].freq == h[j].freq {
		return h[i].word > h[j].word // lexicographically larger = lower priority
	}
	return h[i].freq < h[j].freq
}
func (h WordHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *WordHeap) Push(x any)   { *h = append(*h, x.(WordFreq)) }
func (h *WordHeap) Pop() any     { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }

func topKFrequentWords(words []string, k int) []string {
	freq := make(map[string]int)
	for _, w := range words {
		freq[w]++
	}

	h := &WordHeap{}
	heap.Init(h)

	for word, count := range freq {
		heap.Push(h, WordFreq{word, count})
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	res := make([]string, k)
	for i := k - 1; i >= 0; i-- {
		res[i] = heap.Pop(h).(WordFreq).word
	}

	sort.Slice(res, func(i, j int) bool {
		if freq[res[i]] == freq[res[j]] {
			return res[i] < res[j]
		}
		return freq[res[i]] > freq[res[j]]
	})

	return res
}

package heap

import "container/heap"

// LeetCode 621: Task Scheduler
// Time: O(n log 26) = O(n), Space: O(26) = O(1)

type TaskHeap []int

func (h TaskHeap) Len() int           { return len(h) }
func (h TaskHeap) Less(i, j int) bool { return h[i] > h[j] } // max-heap
func (h TaskHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *TaskHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *TaskHeap) Pop() any          { old := *h; x := old[len(old)-1]; *h = old[:len(old)-1]; return x }

func leastInterval(tasks []byte, n int) int {
	freq := make([]int, 26)
	for _, t := range tasks {
		freq[t-'A']++
	}

	h := &TaskHeap{}
	for _, f := range freq {
		if f > 0 {
			heap.Push(h, f)
		}
	}

	time := 0
	for h.Len() > 0 {
		cycle := n + 1
		var temp []int

		for cycle > 0 && h.Len() > 0 {
			f := heap.Pop(h).(int)
			if f > 1 {
				temp = append(temp, f-1)
			}
			time++
			cycle--
		}

		for _, f := range temp {
			heap.Push(h, f)
		}

		if h.Len() > 0 {
			time += cycle // idle time
		}
	}
	return time
}

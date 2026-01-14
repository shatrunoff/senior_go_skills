package greedy

import "sort"

// LeetCode 435: Non-overlapping Intervals
// Time: O(n log n), Space: O(1)

func eraseOverlapIntervals(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	// Сортируем по концу интервала
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][1] < intervals[j][1]
	})

	count := 0
	end := intervals[0][1]

	for i := 1; i < len(intervals); i++ {
		if intervals[i][0] < end {
			count++ // удаляем пересекающийся
		} else {
			end = intervals[i][1]
		}
	}
	return count
}

// LeetCode 56: Merge Intervals
// Time: O(n log n), Space: O(n)

func merge(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	res := [][]int{intervals[0]}
	for i := 1; i < len(intervals); i++ {
		last := res[len(res)-1]
		if intervals[i][0] <= last[1] {
			last[1] = max(last[1], intervals[i][1])
		} else {
			res = append(res, intervals[i])
		}
	}
	return res
}

// LeetCode 253: Meeting Rooms II
// Time: O(n log n), Space: O(n)

func minMeetingRooms(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	starts := make([]int, len(intervals))
	ends := make([]int, len(intervals))
	for i, interval := range intervals {
		starts[i] = interval[0]
		ends[i] = interval[1]
	}

	sort.Ints(starts)
	sort.Ints(ends)

	rooms := 0
	endPtr := 0

	for i := 0; i < len(starts); i++ {
		if starts[i] < ends[endPtr] {
			rooms++
		} else {
			endPtr++
		}
	}
	return rooms
}

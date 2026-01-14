package hashtable

// LeetCode 347: Top K Frequent Elements
// Bucket sort approach
// Time: O(n), Space: O(n)

func topKFrequent(nums []int, k int) []int {
	// Подсчёт частоты
	freq := make(map[int]int)
	for _, n := range nums {
		freq[n]++
	}

	// Bucket sort: индекс = частота
	buckets := make([][]int, len(nums)+1)
	for num, count := range freq {
		buckets[count] = append(buckets[count], num)
	}

	// Собираем top k с конца
	res := make([]int, 0, k)
	for i := len(buckets) - 1; i >= 0 && len(res) < k; i-- {
		res = append(res, buckets[i]...)
	}
	return res[:k]
}

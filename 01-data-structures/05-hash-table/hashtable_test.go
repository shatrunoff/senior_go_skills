package hashtable

import "testing"

func TestGroupAnagrams(t *testing.T) {
	strs := []string{"eat", "tea", "tan", "ate", "nat", "bat"}
	got := groupAnagrams(strs)
	if len(got) != 3 {
		t.Errorf("expected 3 groups, got %d", len(got))
	}
}

func TestTopKFrequent(t *testing.T) {
	nums := []int{1, 1, 1, 2, 2, 3}
	got := topKFrequent(nums, 2)
	if len(got) != 2 {
		t.Errorf("expected 2 elements, got %d", len(got))
	}
}

func TestLongestConsecutive(t *testing.T) {
	nums := []int{100, 4, 200, 1, 3, 2}
	if got := longestConsecutive(nums); got != 4 {
		t.Errorf("longestConsecutive() = %d, want 4", got)
	}
}

func TestLRUCache(t *testing.T) {
	cache := ConstructorLRU(2)
	cache.Put(1, 1)
	cache.Put(2, 2)
	if cache.Get(1) != 1 {
		t.Error("Get(1) should return 1")
	}
	cache.Put(3, 3) // evicts key 2
	if cache.Get(2) != -1 {
		t.Error("Get(2) should return -1")
	}
}

func TestSubarraySum(t *testing.T) {
	nums := []int{1, 1, 1}
	if got := subarraySum(nums, 2); got != 2 {
		t.Errorf("subarraySum() = %d, want 2", got)
	}
}

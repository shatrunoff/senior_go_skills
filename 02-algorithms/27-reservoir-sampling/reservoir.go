package reservoir

import "math/rand"

type ListNode struct {
	Val  int
	Next *ListNode
}

// LeetCode 382: Linked List Random Node
type Solution struct {
	head *ListNode
}

func Constructor(head *ListNode) Solution {
	return Solution{head}
}

func (s *Solution) GetRandom() int {
	result := s.head.Val
	node := s.head.Next
	i := 2

	for node != nil {
		if rand.Intn(i) == 0 {
			result = node.Val
		}
		node = node.Next
		i++
	}
	return result
}

// LeetCode 398: Random Pick Index
type Solution398 struct {
	nums []int
}

func Constructor398(nums []int) Solution398 {
	return Solution398{nums}
}

func (s *Solution398) Pick(target int) int {
	result := -1
	count := 0

	for i, n := range s.nums {
		if n == target {
			count++
			if rand.Intn(count) == 0 {
				result = i
			}
		}
	}
	return result
}

package boyermoore

// LeetCode 169: Majority Element
// Boyer-Moore Voting Algorithm
// Time: O(n), Space: O(1)

func majorityElement(nums []int) int {
	candidate := nums[0]
	count := 1

	for i := 1; i < len(nums); i++ {
		if count == 0 {
			candidate = nums[i]
			count = 1
		} else if nums[i] == candidate {
			count++
		} else {
			count--
		}
	}
	return candidate
}

// LeetCode 229: Majority Element II (elements appearing > n/3 times)
func majorityElementII(nums []int) []int {
	cand1, cand2 := 0, 1
	count1, count2 := 0, 0

	for _, n := range nums {
		if n == cand1 {
			count1++
		} else if n == cand2 {
			count2++
		} else if count1 == 0 {
			cand1 = n
			count1 = 1
		} else if count2 == 0 {
			cand2 = n
			count2 = 1
		} else {
			count1--
			count2--
		}
	}

	// Verify
	count1, count2 = 0, 0
	for _, n := range nums {
		if n == cand1 {
			count1++
		} else if n == cand2 {
			count2++
		}
	}

	var res []int
	if count1 > len(nums)/3 {
		res = append(res, cand1)
	}
	if count2 > len(nums)/3 {
		res = append(res, cand2)
	}
	return res
}

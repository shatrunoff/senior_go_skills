package bitmanipulation

// LeetCode 190: Reverse Bits
// Time: O(1), Space: O(1)

func reverseBits(num uint32) uint32 {
	var res uint32
	for i := 0; i < 32; i++ {
		res = (res << 1) | (num & 1)
		num >>= 1
	}
	return res
}

// LeetCode 231: Power of Two
// Time: O(1), Space: O(1)

func isPowerOfTwo(n int) bool {
	return n > 0 && n&(n-1) == 0
}

// LeetCode 342: Power of Four
func isPowerOfFour(n int) bool {
	// Power of 2 AND bit is at even position (0, 2, 4...)
	return n > 0 && n&(n-1) == 0 && n&0x55555555 != 0
}

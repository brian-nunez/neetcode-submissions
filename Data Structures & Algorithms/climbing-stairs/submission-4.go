func climbStairs(n int) int {
	if n <= 2 {
		return n
	}

	left := 1
	right := 2

	for i := 3; i < n; i++ {
		curr := left + right
		left = right
		right = curr
	}

	return left + right
}

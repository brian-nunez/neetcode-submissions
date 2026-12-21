var seen = map[int]int64{}

func climbStairs(n int) int64 {
	if n <= 2 {
		return int64(n)
	}

	left, ok := seen[n - 1]
	if !ok {
		left = climbStairs(n - 1)
		seen[n - 1] = left
	}

	right, ok := seen[n - 2]
	if !ok {
		right = climbStairs(n - 2)
		seen[n - 2] = right
	}

	return int64(left + right)
}

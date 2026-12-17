var seen = map[int]int64{}

func climbStairs(n int) int64 {
	if n <= 2 {
		return int64(n)
	}

	var left int64
	if val, ok := seen[n-1]; ok {
		left = val
	} else {
		left = climbStairs(n-1)
		seen[n-1] = left
	}

	var right int64
	if val, ok := seen[n-2]; ok {
		right = val
	} else {
		right = climbStairs(n-2)
		seen[n-2] = right
	}

	return left + right
}

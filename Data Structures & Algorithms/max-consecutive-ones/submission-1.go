func findMaxConsecutiveOnes(nums []int) int {
	count := 0
	highest := 0

	for _, num := range nums {
		if num == 1 {
			count++
		} else {
			highest = max(count, highest)
			count = 0
		}
	}

	return max(highest, count)
}

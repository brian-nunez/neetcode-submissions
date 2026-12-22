func sortColors(nums []int) {
    counts := [3]int{0, 0, 0}

	for _, color := range nums {
		counts[color] += 1
	}

	i := 0 
	for j, colorCount := range counts {
		for range colorCount {
			nums[i] = j
			i++
		}
	}
}

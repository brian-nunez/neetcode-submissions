func canFinish(piles []int, speed int, h int) bool{
	hours := 0

	for _, p := range piles {
		hours += p / speed
		if p % speed != 0 {
			hours++
		}
	}

	return hours <= h
}

func minEatingSpeed(piles []int, h int) int {
	maxCount := slices.Max(piles)

	left := 1
	right := maxCount

	for left < right {
		mid := left + (right - left) / 2

		if canFinish(piles, mid, h) {
			right = mid
		} else {
			left = mid + 1
		}
	}

	return right
}

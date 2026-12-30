func GetDistance(point []int) int {
	return point[0] * point[0] + point[1] * point[1]
}

func quickSort(list [][]int, startIndex int, endIndex int) {
	if endIndex-startIndex+1 <= 1 {
		return
	}

	pivot := list[endIndex]
	left := startIndex

	for i := startIndex; i < endIndex; i++ {
		if GetDistance(list[i]) < GetDistance(pivot) {
			list[left], list[i] = list[i], list[left]
			left++
		}
	}

	list[endIndex], list[left] = list[left], pivot

	quickSort(list, startIndex, left - 1)
	quickSort(list, left + 1, endIndex)
}

// O(nlogn) Time, O(k)
func kClosest(points [][]int, k int) [][]int {
	quickSort(points, 0, len(points) - 1)

	return points[:k]
}

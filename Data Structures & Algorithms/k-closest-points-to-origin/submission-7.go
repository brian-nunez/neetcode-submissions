func GetDistance(point []int) int {
	return point[0] * point[0] + point[1] * point[1]
}

func quickSort(list [][]int, s int, e int) {
	if e-s+1 <= 1 {
		return
	}

	pivot := list[e]
	left := s

	for i := s; i < e; i++ {
		if GetDistance(list[i]) < GetDistance(pivot) {
			list[left], list[i] = list[i], list[left]
			left++
		}
	}

	list[e], list[left] = list[left], pivot

	quickSort(list, s, left - 1)
	quickSort(list, left + 1, e)
}

func kClosest(points [][]int, k int) [][]int {
	quickSort(points, 0, len(points) - 1)

	return points[:k]
}

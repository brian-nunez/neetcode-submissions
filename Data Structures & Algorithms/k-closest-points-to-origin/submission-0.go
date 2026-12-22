func distance(x, y int) int {
	return x*x + y*y
}

func quickSort(list [][]int, startIndex int, endIndex int) {
	if endIndex-startIndex+1 <= 1 {
		return
	}

	pivot := list[endIndex]
	left := startIndex

	for i := startIndex; i < endIndex; i++ {
		if distance(list[i][0], list[i][1]) < distance(pivot[0], pivot[1]) {
			list[i], list[left] = list[left], list[i]
			left++
		}
	}

	list[endIndex], list[left] = list[left], pivot

	quickSort(list, startIndex, left - 1)
	quickSort(list, left + 1, endIndex)
}

func kClosest(points [][]int, k int) [][]int {
	quickSort(points, 0, len(points) - 1)

	return points[:k]
}

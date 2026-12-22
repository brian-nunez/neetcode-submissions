func binarySearch(list []int, target int) bool {
	left := 0
	right := len(list) - 1

	for left <= right {
		mid := (left + right) / 2

		if list[mid] == target {
			return true
		} else if list[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return false
}

func searchMatrix(matrix [][]int, target int) bool {
	left := 0
	right := len(matrix) - 1

	for left <= right {
		mid := (left + right) / 2

		innerLength := len(matrix[mid]) - 1
		if matrix[mid][0] <= target &&  matrix[mid][innerLength] >= target {
			return binarySearch(matrix[mid], target)
		} else if matrix[mid][0] > target {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return false
}

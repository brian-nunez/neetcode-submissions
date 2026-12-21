// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func merge(arr []Pair, s int, mid int, e int) {
	left := s
	right := mid + 1

	sorted := make([]Pair, 0, e-s+1)

	for left <= mid && right <= e {
		if arr[left].Key <= arr[right].Key {
			sorted = append(sorted, arr[left])
			left++
		} else {
			sorted = append(sorted, arr[right])
			right++
		}
	}

	for left <= mid {
		sorted = append(sorted, arr[left])
		left++
	}

	for right <= e {
		sorted = append(sorted, arr[right])
		right++
	}

	copy(arr[s:e+1], sorted)
}

func mergeSortSide(arr []Pair, s int, e int) []Pair {
	if e - s + 1 <= 1 {
		return arr
	}

	mid := (e + s) / 2
	mergeSortSide(arr, s, mid)
	mergeSortSide(arr, mid + 1, e)

	merge(arr, s, mid, e)

	return arr
}

func mergeSort(pairs []Pair) []Pair {
	return mergeSortSide(pairs, 0, len(pairs) - 1)
}

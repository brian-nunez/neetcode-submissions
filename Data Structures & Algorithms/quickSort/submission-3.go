// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

func quickSort(list []Pair, startIndex int, endIndex int) {
	if endIndex-startIndex+1 <= 1 {
		return
	}	

	pivot := list[endIndex]
	left := startIndex

	for i := startIndex; i < endIndex; i++ {
		if list[i].Key < pivot.Key {
			list[i], list[left] = list[left], list[i]
			left++
		}
	}

	list[endIndex], list[left] = list[left], list[endIndex]

	quickSort(list, startIndex, left - 1)
	quickSort(list, left+1, endIndex)

}

func QuickSort(pairs []Pair) []Pair {
	quickSort(pairs, 0, len(pairs) - 1)

	return pairs
}

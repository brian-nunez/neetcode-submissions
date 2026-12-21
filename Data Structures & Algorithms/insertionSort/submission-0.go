// Definition for a pair.
// type Pair struct {
//     Key   int
//     Value string
// }

import "slices"

func insertionSort(pairs []Pair) [][]Pair {
	state := [][]Pair{}
	n := len(pairs)

	if n == 0 {
		return state
	}

	if n == 1 {
		state = append(state, slices.Clone(pairs))
		return state		
	}

	for i := range n {
		j := i - 1
		
		for j >= 0 && pairs[j + 1].Key < pairs[j].Key {
			tmp := pairs[j+1]
			pairs[j+1] = pairs[j]
			pairs[j] = tmp
			j--
		}

		
		state = append(state, slices.Clone(pairs))
	}

	return state
}

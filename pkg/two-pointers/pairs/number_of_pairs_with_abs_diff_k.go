package pairs

import (
	"slices"
)

// 1. Sort the elements .. to have them in increasing order.
// 2. we keep on checking max -min difference between the window if
// it is <= K, if yes - then increament count and keep expanding window
// else shrink the window to have a probablity of increasing min and dec-
// sing max.
// Given non negative integers
func findEveryPairWithAbsDiffLessThanEqualToK(input []int, k int) int {
	if len(input) == 0 || k < 0 {
		return 0
	}

	size := len(input)
	slices.Sort(input)

	count := 0

	i := 0
	for j := 1; j < size; j++ {
		for input[j]-input[i] > k {
			// increment i
			i++
		}

		// update count.
		count += j - i // (j-i) pairs get added every time.
	}
	return count
}

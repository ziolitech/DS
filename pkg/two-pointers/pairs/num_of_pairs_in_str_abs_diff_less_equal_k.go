package pairs

import "slices"

// Given a string having just ASCII chars, find num of pairs.
func FindNumOfPairsInStrWithAbsDiffLessEqualK(input string, k int) int {
	if len(input) < 2 || k < 0 {
		return 0
	}

	sortedBytes := SortASCII(input)
	count := 0
	i := 0

	for j := 0; j < len(sortedBytes); j++ {
		// Cast each byte to int before subtracting to prevent uint8 underflow
		for int(sortedBytes[j])-int(sortedBytes[i]) > k {
			i++
		}
		// All elements from i to j-1 form valid pairs with j
		count += j - i
	}

	return count
}

func SortASCII(s string) []byte {
	b := []byte(s)
	slices.Sort(b)
	return b
}

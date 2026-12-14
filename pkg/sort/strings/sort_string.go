package sort

import "slices"

func SortASCII(s string) string {
	// type casting to slice of bytes.
	b := []byte(s)
	// inplace sort.
	slices.Sort(b)
	return string(s)
}

package subarrays

// Given an array of non negative integers
// Refer : https://tinyurl.com/two-ptr
func FindNumberOfSubarraysGreaterThanK(input []int, k int) int {
	n := len(input)

	//
	if k <= 0 {
		return n * (n + 1) / 2
	}

	i, sum, count := 0, 0, 0

	for j := 0; j < n; j++ {
		sum += input[j]

		// valid cond.
		for sum >= k {
			// count
			count += (n - 1) - j + 1 // = n-j
			// shrink the window to see if j is still valid
			sum -= input[i]
			i++
		}

		// do nothing .. j will expand the window to increase
		// the sum to make it >= k
	}

	return count
}

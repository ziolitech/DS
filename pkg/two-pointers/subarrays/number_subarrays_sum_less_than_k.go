package subarrays

// Given an array, find number of subarrays - whose sum <= K.
// leverages two poiter template to solve this ..
func FindNumberOfSubarraysSumLessThanK(input []int, k int) int {
	// result vars
	var count int

	size := len(input)
	sum := 0
	for i, j := 0, 0; j < size; j++ {
		sum += input[j]
		// shrink the window .. if the condition fails.
		for sum > k {
			// sum is greater .. remove ith element
			sum -= input[i]
			i++
		}

		count += j - i + 1
	}

	return count
}

// 1 3 5 7    21  3 , k = 5, ans = 5
// Flow : i can go 1 ahead of j ..in that case count addition would be 0
// in the next iteration - i and j both will be at same place and if the condition
// satisfies then there will addition of subarrays.

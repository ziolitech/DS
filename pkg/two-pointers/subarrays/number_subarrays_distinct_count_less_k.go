package subarrays

// Here we leverage map to count the number of unique elements in a subarrays
// while expanding or shrinking the window we need to change the frequency of the
// elements as well.
// Here more window means there is a probability of having more number of subarrays
// which can satisfy the condition .. so there is a monotonicity.
// Monotonicity  - is the trigger for the having ..
func FindNumberOfSubarraysWithDistinctCountLessThanK(input []int, k int) int {
	// result var
	var count int
	dCountMap := make(map[int]int)

	for i, j := 0, 0; j < len(input); j++ {
		// increament the frequency.
		dCountMap[input[j]] += 1
		// distinct element count
		dCount := len(dCountMap)
		for dCount > k {
			// shrink window
			// reduce the freq
			dCountMap[input[i]] -= 1
			// if freq == 0, the del
			if freq, _ := dCountMap[input[i]]; freq == 0 {
				delete(dCountMap, input[i])
			}
			i++
			dCount = len(dCountMap)
		}

		count += j - i + 1
	}
	return count
}

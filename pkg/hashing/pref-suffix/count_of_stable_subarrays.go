package prefsuffix

// Refer : https://leetcode.com/problems/stable-subarrays-with-equal-boundary-and-interior-sum/description/

type Key struct {
	// check if we need int64
	prefixSum int64
	val       int
}

func countOfStableSubarrays(input []int) int64 {
	// result vars
	var count int

	// state vars
	freq := make(map[Key]int, len(input))
	var prefixSum int64

	for i := range input {
		//
		if i >= 2 {
			l := i - 2 // left boundary
			key := Key{
				val:       input[l],
				prefixSum: prefixSum - int64(input[i-1]),
			}

			freq[key]++
		}

		lookupKey := Key{
			val:       input[i],
			prefixSum: prefixSum - int64(input[i]),
		}

		count += freq[lookupKey]

		prefixSum += int64(input[i])
	}
	return int64(count)
}

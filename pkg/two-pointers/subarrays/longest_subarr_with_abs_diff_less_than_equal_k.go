package subarrays

import (
	"github.com/craftizmv/DS/pkg/sets"
)

// Refer : https://leetcode.com/problems/longest-continuous-subarray-with-absolute-diff-less-than-or-equal-to-limit/description/
/*
constraint:
	1 <= nums.length <= 10^5
	1 <= nums[i] <= 10^9 // pos numbers
	0 <= limit <= 10^9
*/
// Need |max - min| <= limit (for every pair in subarray)
func FindLongestSubarrWithAbsDiffLessThanK(input []int, k int) int {
	size := len(input)

	if size == 0 || k < 0 {
		return 0
	}

	maxi := 0

	// add to see in the map .. set the longest
	// dist after getting the diff of (max-min+1)

	sSet := sets.NewSortedSet[int]()

	// 2 ptr approach
	i := 0
	for j := 0; j < len(input); j++ {
		sSet.Add(input[j])

		// i won't be able to surpass j as below condition would make diff 0
		// for i == j
		for sSet.Bottom()-sSet.Top() > k && i <= j {
			// we remove the ith element and that can result in increase min, decrease max.
			sSet.Remove(input[i])
			// increament ith position.
			i++
		}

		maxi = max(maxi, sSet.TotalLen())
	}

	return maxi
}

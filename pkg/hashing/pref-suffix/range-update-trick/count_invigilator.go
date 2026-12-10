package rangeupdatetrick

// Deals with application of range update trick.
// # AGODA.
// Given n students and with their exam times - we need to find the time windows where the invigilator
// would be present ... invigilator would be present iff .. at least K students are present => students >= K.

// Constraint max time window can be 10⁶ + 1.

// Needs
// slice of this size .. ?
// to add 1 to the window +1 to start of the time range .. -1 to stop the time propogation
// calc. the prefix sum.

// windows contain .. slice of slice having .. time ranges in which student i .. has an exam
// k represent min number of students needed in a given window for invigilator to be present.
// Returns the slice containing .. ans for the queries .. answering how many invigilators are present.
func countInvigilator(windows [][]int, k int, queries [][]int) []int {
	MAX := 1000000

	// represents the timeframe in which the students are present.
	p := make([]int, MAX+5) // this syntax initilises the capacity upfront.

	// tracks the max end of the window.
	maxi := 0

	// capacity is defined .. append does it from the start.
	ans := make([]int, 0, len(queries))

	for i := range windows {
		window := windows[i]
		start := window[0]
		end := window[1]

		maxi = max(maxi, end)

		p[start] += 1
		p[end+1] -= 1
	}

	// calculate the exclusive prefix sum.
	for i := 1; i <= maxi+2; i++ {
		p[i] += p[i-1]
	}

	// convert to 0,1
	for i := 1; i <= maxi+2; i++ {
		if p[i] >= k {
			p[i] = 1
		} else {
			p[i] = 0
		}
	}

	// aggregate 1's and 0's to know where the invig was present or not.
	for i := 1; i <= maxi+2; i++ {
		p[i] += p[i-1]
	}

	for i := range queries {
		query := queries[i]
		ans = append(ans, p[query[1]]-p[query[0]-1])
	}

	return ans
}

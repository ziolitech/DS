package prefsuffix

// Ref : https://leetcode.com/contest/weekly-contest-460/problems/maximum-number-of-subsequences-after-one-inserting/

// Return the maximum number of "LCT" subsequences that can be formed
//  in the resulting string after at most one insertion.

// Approach :
//  - we have 3 cases here.
// either we add L, C or T .. adding any other char will not have any benefit.
// Case 1 : If we add L at pos i then we have to maximize suffixCT[i] or count of CT's to the right
// Case 2 : If we add T at pos i, then we have to maximize count of LC's on the left or prefix of LC's
// Case 3 : If we add C at pos i, then we have to maximize coint of L's on the left and count of T's on
// the right, or maximize prefixL[i] or suffixT[i]
//  - use the running aggregated count of LC and CT.
// Constraints:

// 1 <= s.length <= 10⁵
// s consists of uppercase English letters.
// TC = O(n)
// SC = O(1) /// we dont use prefix or suffix sum .. rather we use aggregated values.
func maxNumOfLCTSeqAfterOneInsert(input string) int64 {
	var (
		// this is needed as we want to track number of remainting T's
		// at any given pit, needed to calculated gain when adding C.
		totalT int64

		lCount int64
		cCount int64

		lcCount int64
		ctCount int64

		base    int64
		mxGainC int64
		mxGain  int64
		// base count of 'LCT' in the existing string
	)

	for i := 0; i < len(input); i++ {
		if input[i] == 'T' {
			totalT += 1
		}
	}

	remainingT := totalT

	// looping to count the effect of all
	for i := 0; i < len(input); i++ {
		gainC := lCount * remainingT
		if gainC > mxGainC {
			mxGainC = gainC
		}

		switch input[i] {
		case 'L':
			lCount++
		case 'C':
			lcCount += lCount
			cCount++

		case 'T':
			// base
			base += lcCount
			ctCount += cCount
			remainingT--
		}
	}

	mxGain = mxGainC

	// considering L getting added at the beginning.
	if ctCount > mxGain {
		mxGain = ctCount
	}

	// considering T getting added at the end
	if lcCount > mxGain {
		mxGain = lcCount
	}

	return base + mxGain
}

// TODO : Solve it using the prefixCount and suffix Count way.

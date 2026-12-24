package coursek

/*
	Given an integer array nums (positive, zero, or negative), choose a subset of
	elements such that no two chosen elements are adjacent in nums (|i - j| > 1
	for any two chosen indices i, j), maximizing their sum. (In case all given numbers are
	negative then return empty subset with sum 0.)


	Example :- {2,4,6,7,8}

	Answer:- {2+6+8=16}
*/

/*
	   Approach:
	     - Dp[i] = indicates max sum of any subset until i-th position.
		 - Dp[0] = max(a[0],0)
		 - Dp[1] = max(a[1],dp[0])
		 - Dp[i] = max(a[i] + dp[i-2], dp[i-1])
*/

// Old thought version
// func findMaxSubsetSum(a []int) int {
// 	if len(a) == 0 {
// 		return 0
// 	}

// 	if len(a) == 1 {
// 		return max(a[0],0)
// 	}

// 	if len(a) == 2 {
// 		return max(max(a[0], a[1]),0)
// 	}

// 	dp := make([]int, len(a)+1)
// 	dp[0] = max(a[0], 0) // As you are accessing the dp[0].. you need to declare length not just capacity.
// 	dp[1] = max(a[1], dp[0])
// 	size := len(a)

// 	for i := 2; i < size; i++ {
// 		dp[i] = max(a[i]+dp[i-2], dp[i-1])
// 	}

// 	if dp[size-1] <= 0 {
// 		return 0
// 	}

// 	return dp[size-1]
// }

// concised version
func findMaxSubsetSum(a []int) int {
	n := len(a)
	if n == 0 {
		return 0
	}

	dp := make([]int, len(a))
	dp[0] = max(a[0], 0) // As you are accessing the dp[0].. you need to declare length not just capacity.
	if n == 1 {
		return dp[0]
	}

	dp[1] = max(a[1], dp[0])

	for i := 2; i < n; i++ {
		dp[i] = max(a[i]+dp[i-2], dp[i-1])
	}

	return dp[n-1]
}

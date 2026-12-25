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

/*

We are given ‘2’ arrays . Select some elements from both of these arrays (select a subset) such that:-

--->1. Sum of those elements is maximum(Sum of the subset is maximum).

--->2. No 2 elements in the subset should be consecutive.(Note:-If you select,
say the 5th element from Array-1, then you are not allowed to select 4th element
 from either Array-1 or Array-2 nor are you allowed to select the 5th element
 from Array -2 all of them are considered consecutive :-) )

Example:->

Array 1(a1) : {1,5,3,21234}

Array 2(a2) : {-4509,200,3,40}

Answer:- (200+21234=21434)
*/

// #TODO
// Recurrence Relation : dp[i]=max( max(a1[i],a2[i]) + dp[i-2] // include case , dp[i-1] // exclude case.)
func findMaxSumSubsetTwoArr(a1 []int, a2 []int) int {
	n1, n2 := len(a1), len(a2)

	// invalid input.
	if n1 != n2 || n1 == 0 || n2 == 0 {
		return 0
	}

	dp := make([]int, n1)

	dp[0] = max(max(a1[0], a2[0]), 0)
	if n1 == 1 {
		return dp[0]
	}

	dp[1] = max(max(a1[1], a2[1]), dp[0])
	for i := 2; i < n1; i++ {
		dp[i] = max(max(a1[i], a2[i])+dp[i-2], dp[i-1])
	}

	return dp[n1-1]
}

/*
We are given a number ‘x’, we want to reduce it to ‘1’ in minimum number of steps possible!!

At each step, we are allowed to :

1)Decrement the given number by ‘1’……..(i)

2)Decrement the given number by ‘2’ ………..(ii)

3)Divide the given number by ‘7’ only if it is divisible by ‘7’……..(iii)

So how do we solve this problem(find the minimum number of steps to reduce any given ‘x’ to ‘1’) ?
Note : x >= 0.
*/
func minStepsToReduceToOne(x int) int {
	// min number of steps to reduce 1 from 1 is 0.
	if x == 1 {
		return 0
	}

	if x == 2 {
		return 1
	}

	dp := make([]int, x+1)
	dp[1] = 0
	dp[2] = 1

	for i := 3; i <= x; i++ {
		if i%7 == 0 {
			dp[i] = min(1+dp[i-1], 1+dp[i-2], 1+dp[i/7])
		} else {
			dp[i] = min(1+dp[i-1], 1+dp[i-2])
		}
	}
	return dp[x]
}

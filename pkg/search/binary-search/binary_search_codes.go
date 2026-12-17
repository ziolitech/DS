package binarysearch

// Problem : Given a string containing 'T' and 'F' char.
// Find the index pos for first occurence of T.
// Example : "FFFFFFFFFFTTTTTTT" output : 10 (10 th position has first occurence of T)

func firstTrueBinarySearch(s string) int {
	result := -1
	left, right := 0, len(s)-1
	for left <= right {
		mid := left + (right-left)/2
		if s[mid] == 'T' {
			result = mid
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return result
}

// Given an inter arr which is sorted, find an element
func searchElementInSortedArr(input []int, k int) bool {
	left, right := 0, len(input)-1

	for left <= right {
		mid := left + (right-left)/2
		if input[mid] > k {
			right = mid - 1
		} else if input[mid] < k {
			left = mid + 1
		} else {
			// early return
			return true
		}
	}

	return false
}

// Given - an array of integers in non-decreasing order
// find the starting and ending position of a given
// target value.
/*
	Constraints:

	0 <= nums.length <= 10^5
	-10^9 <= nums[i] <= 10^9
	nums is a non-decreasing array.
	-10^9 <= target <= 10^9
*/
func firstAndLastPosElement(input []int, target int) []int {
	first := findBoundOfElement(input, target, true)
	if first == -1 {
		return []int{-1, -1}
	}
	last := findBoundOfElement(input, target, false)
	return []int{first, last}
}

// returns the first, or last pos based on  isFirst flag
func findBoundOfElement(input []int, target int, isFirst bool) int {
	left, right := 0, len(input)-1
	bound := -1

	for left <= right {
		mid := left + (right-left)/2 // mid pos
		if input[mid] == target {
			bound = mid
			if isFirst {
				right = mid - 1
			} else {
				left = mid + 1
			}
		} else if input[mid] > target {
			right = mid - 1
		} else {
			left = mid + 1
		}

	}
	return bound
}

// Given a sorted array - return index of the number which is
// just greater than x. Returns the position of the intended num.
// TODO: Dry Run
func findNearestUpperBound(nums []int, x int) int {
	if len(nums) == 0 {
		return -1
	}
	// creating 2 pointers to check vals on the left and right.
	left, right := 0, len(nums)-1

	// Approach :
	// if mid is > x and then check mid-1 .. if that is greater than x
	// then make the right to mid-1
	// else if mid-1 <= x, then next to x will be mid.
	// else if mid < x.. then left becomes mid + 1.

	for left <= right {
		mid := left + (right-left)/2
		if nums[mid] > x {
			if mid >= 1 && nums[mid-1] > x {
				right = mid - 1
			} else {
				// means mid-1 <= x, then next to x will be mid.
				return mid
			}
		} else {
			left = mid + 1
		}
	}

	return -1
}

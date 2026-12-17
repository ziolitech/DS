package binarysearch

// Given an array which was rotated a kth position (unknown) after sorting.
// find the position of the intended element in that.
// Approach 1 : find the pivot point.
// based on the pivot point .. search in the left or right part.
// Pivot point can be min or max in the array:
// Observation:
// Max pos means : lets say mid = max .. the mid - 1 and mid+1 both
// will be smaller than mid.
// min pos means : mid-1 and mid+1 both will be greater.
func searchInRotatedSortedArr(input []int, target int) int {
	if len(input) == 0 {
		return -1
	}

	if len(input) == 1 {
		if input[0] == target {
			// early return
			return 0
		}
		return -1
	}

	pivotPos, isMax := searchPivotPos(input)
	if pivotPos == -1 {
		// array is not rotated or rotated full length.
		return binarySearch(input, 0, len(input)-1, target)
	}

	var leftStart, leftEnd, rightStart, rightEnd int
	if isMax {
		leftStart, leftEnd = 0, pivotPos
		rightStart, rightEnd = pivotPos+1, len(input)-1
	} else {
		leftStart, leftEnd = 0, pivotPos-1
		rightStart, rightEnd = pivotPos, len(input)-1
	}

	if target >= input[leftStart] && target <= input[leftEnd] {
		return binarySearch(input, leftStart, leftEnd, target)
	}

	return binarySearch(input, rightStart, rightEnd, target)
}

// return the pos of pivot anf true if it is a max pivot.
func searchPivotPos(input []int) (int, bool) {
	left, right := 0, len(input)-1

	maxPos := len(input) - 1

	for left <= right {
		// we will calc the mid
		// Poss 1 : If left and right of mid both are greater then
		// mid is min pivot.
		// Poss2 : if left and right both are smaller then max pivot.
		// P3 : if mid > arr[len-1].. then you are on the left part of the arr.
		// else P4. you are on the right part of the array.
		mid := left + (right-left)/2

		if input[mid] > input[maxPos] {
			// left part
			if mid+1 < len(input) && input[mid] > input[mid+1] {
				// this is the max pivot val.
				return mid, true
			}
			left = mid + 1
		} else {
			// right part
			if mid >= 1 && input[mid] < input[mid-1] {
				return mid, false
			}
			right = mid - 1
		}
	}

	return -1, false
}

func binarySearch(arr []int, left, right, target int) int {
	for left <= right {
		mid := left + (right-left)/2
		if arr[mid] == target {
			return mid
		}
		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return -1
}

// another way to solve this - more terse.
func searchRotatedTwoPass(nums []int, target int) int {
	n := len(nums)
	if n == 0 {
		return -1
	}

	// Pass 1: Find index of the minimum element
	left, right := 0, n-1
	for left < right {
		mid := left + (right-left)/2
		if nums[mid] > nums[right] {
			left = mid + 1
		} else {
			right = mid
		}
	}
	minIdx := left

	if target >= nums[minIdx] && target <= nums[n-1] {
		return binarySearch(nums, minIdx, n-1, target)
	}
	return binarySearch(nums, 0, minIdx-1, target)
}

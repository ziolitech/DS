package binarysearch

import "testing"

func Test_searchInRotatedSortedArr(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input  []int
		target int
		want   int
	}{
		{
			"test - search in rotated sorted array",
			[]int{5, 6, 7, 8, 9, 10, 0, 1, 2, 3, 4},
			9,
			4,
		},
		{
			"test - search in rotated sorted array",
			[]int{1},
			1,
			0,
		},
		{
			"test - search in rotated sorted array",
			[]int{2, 1},
			1,
			1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchInRotatedSortedArr(tt.input, tt.target)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("searchInRotatedSortedArr() = %v, want %v", got, tt.want)
			}
		})
	}
}

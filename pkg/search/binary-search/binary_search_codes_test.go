package binarysearch

import "testing"

func Test_firstTrueBinarySearch(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		s    string
		want int
	}{
		{
			"simple BS Test -1",
			"FFFFFFFFFFTTTTTTT",
			10,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := firstTrueBinarySearch(tt.s)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("firstTrueBinarySearch() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_searchElementInSortedArr(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input []int
		k     int
		want  bool
	}{
		{
			"simple bt - test find an element",
			[]int{1, 2, 5, 6, 6},
			3,
			false,
		},
		{
			"simple bt - test find an element",
			[]int{1, 2, 4, 6, 7},
			4,
			true,
		},
		{
			"simple bt - test find an element",
			[]int{7},
			7,
			true,
		},
		{
			"simple bt - test find an element",
			[]int{},
			9,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchElementInSortedArr(tt.input, tt.k)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("searchElementInSortedArr() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_firstAndLastPosElement(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input  []int
		target int
		want   []int
	}{
		{
			"simple test",
			[]int{12, 13, 15, 17, 20, 20, 20, 22, 25, 27},
			20,
			[]int{4, 6},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := firstAndLastPosElement(tt.input, tt.target)
			// TODO: update the condition below to compare got with tt.want.
			// check how to comapre slices
			if tt.want[0] != got[0] {
				t.Errorf("firstElement() = %v, want %v", got, tt.want)
			}

			if tt.want[1] != got[1] {
				t.Errorf("LastPosElement() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_findNearestUpperBound(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nums []int
		x    int
		want int
	}{
		{
			"Test - FindNearestUpperBound - 1",
			[]int{5},
			3,
			0,
		},
		{
			"Test - FindNearestUpperBound - 1",
			[]int{2, 5, 8},
			1,
			0,
		},
		{
			"Test - FindNearestUpperBound - 1",
			[]int{2, 5, 8},
			5,
			2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findNearestUpperBound(tt.nums, tt.x)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("findNearestUpperBound() = %v, want %v", got, tt.want)
			}
		})
	}
}

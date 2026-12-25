package coursek

import "testing"

func Test_findMaxSubsetSum(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		a    []int
		want int
	}{
		{
			"simple test -1",
			[]int{2, 4, 6, 7, 8},
			16,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findMaxSubsetSum(tt.a)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("findMaxSubsetSum() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_minStepsToReduceToOne(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		x    int
		want int
	}{
		{
			"simple test -1",
			14,
			2,
		},
		{
			"simple test -2",
			10,
			3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := minStepsToReduceToOne(tt.x)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("minStepsToReduceToOne() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_findMaxSumSubsetTwoArr(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		a1   []int
		a2   []int
		want int
	}{
		{
			"simple test -1",
			[]int{1, 5, 3, 21234},
			[]int{-4509, 200, 3, 40},
			21434,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findMaxSumSubsetTwoArr(tt.a1, tt.a2)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("findMaxSumSubsetTwoArr() = %v, want %v", got, tt.want)
			}
		})
	}
}

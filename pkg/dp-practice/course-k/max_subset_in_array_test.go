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

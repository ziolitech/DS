package rangeupdatetrick

import "testing"

func Test_countInvigilator(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		windows [][]int
		k       int
		queries [][]int
		want    []int
	}{
		{
			"simpme tc 1",
			[][]int{
				{1, 20},
				{3, 5},
				{4, 6},
				{5, 8},
			},
			3,
			[][]int{
				{4, 6},
			},
			[]int{3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countInvigilator(tt.windows, tt.k, tt.queries)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want[0] != got[0] {
				t.Errorf("countInvigilator() = %v, want %v", got, tt.want)
			}
		})
	}
}

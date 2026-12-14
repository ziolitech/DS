package pairs

import "testing"

func Test_findEveryPairWithAbsDiffLessThanEqualToK(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input []int
		k     int
		want  int
	}{
		{
			"simpe test -1",
			[]int{1, 6, 3, 18, 4, 9},
			10,
			11,
		},
		{
			"simpe test -2",
			[]int{1, 3, 2},
			2,
			3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findEveryPairWithAbsDiffLessThanEqualToK(tt.input, tt.k)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("findEveryPairWithAbsDiffLessThanEqualToK() = %v, want %v", got, tt.want)
			}
		})
	}
}

package prefsuffix

import "testing"

func Test_countOfStableSubarrays(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input []int
		want  int64
	}{
		{
			"stable subarr simple test -1",
			[]int{3, 3, 3},
			1,
		},
		{
			"stable subarr simple test -2",
			[]int{9, 3, 3, 3, 9},
			2,
		},
		{
			"stable subarr simple test -2",
			[]int{1, 1, 1},
			1,
		},
		{
			"stable subarr simple test -2",
			[]int{1, 1, 1, 1},
			2,
		},
		{
			"stable subarr simple test -2",
			[]int{-4, 4, 0, 0, -8, -4},
			1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countOfStableSubarrays(tt.input)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("countOfStableSubarrays() = %v, want %v", got, tt.want)
			}
		})
	}
}

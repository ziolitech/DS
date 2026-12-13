package subarrays_test

import (
	"testing"

	"github.com/craftizmv/DS/pkg/two-pointers/subarrays"
)

func TestFindLongestSubarrWithAbsDiffLessThanK(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input []int
		k     int
		want  int
	}{
		// {
		// 	"simple test - 1 : longest subarr with abs diff less than k",
		// 	[]int{1, 2, 3, 4, 5},
		// 	3,
		// 	4,
		// },
		// {
		// 	"simple test - 2 : longest subarr with abs diff less than k",
		// 	[]int{8, 2, 4, 7},
		// 	4,
		// 	2,
		// },
		{
			"simple test - 3 : longest subarr with abs diff less than k",
			[]int{4, 2, 2, 2, 4, 4, 2, 2},
			0,
			3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := subarrays.FindLongestSubarrWithAbsDiffLessThanK(tt.input, tt.k)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("FindLongestSubarrWithAbsDiffLessThanK() = %v, want %v", got, tt.want)
			}
		})
	}
}

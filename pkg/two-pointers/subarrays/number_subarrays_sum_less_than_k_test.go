package subarrays_test

import (
	"testing"

	"github.com/craftizmv/DS/pkg/two-pointers/subarrays"
)

func TestFindNumberOfSubarraysSumLessThanK(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input []int
		k     int
		want  int
	}{
		{
			"simple - number of subarrays sum",
			[]int{1, 3, 5, 7, 21, 3},
			5,
			5,
		},
		{
			"simple - number of subarrays sum",
			[]int{2, 1, 1, 5, 8},
			4,
			6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := subarrays.FindNumberOfSubarraysSumLessThanK(tt.input, tt.k)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("FindNumberOfSubarraysSumLessThanK() = %v, want %v", got, tt.want)
			}
		})
	}
}

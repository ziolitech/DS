package subarrays_test

import (
	"testing"

	"github.com/craftizmv/DS/pkg/two-pointers/subarrays"
)

func TestFindNumberOfSubarraysWithDistinctCountLessThanK(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input []int
		k     int
		want  int
	}{
		{
			"simple - test-1",
			[]int{1, 2, 3},
			2,
			5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := subarrays.FindNumberOfSubarraysWithDistinctCountLessThanK(tt.input, tt.k)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("FindNumberOfSubarraysWithDistinctCountLessThanK() = %v, want %v", got, tt.want)
			}
		})
	}
}

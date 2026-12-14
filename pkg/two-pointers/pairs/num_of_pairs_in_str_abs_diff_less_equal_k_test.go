package pairs_test

import (
	"testing"

	"github.com/craftizmv/DS/pkg/two-pointers/pairs"
)

func TestFindNumOfPairsInStrWithAbsDiffLessEqualK(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		k     int
		want  int
	}{
		{
			"simple test - 1",
			"abcabc",
			2,
			15,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pairs.FindNumOfPairsInStrWithAbsDiffLessEqualK(tt.input, tt.k)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("FindNumOfPairsInStrWithAbsDiffLessEqualK() = %v, want %v", got, tt.want)
			}
		})
	}
}

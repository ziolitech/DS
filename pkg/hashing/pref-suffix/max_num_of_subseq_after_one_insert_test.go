package prefsuffix

import "testing"

func Test_maxNumOfLCTSeqAfterOneInsert(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		input string
		want  int64
	}{
		{
			"simple test - find num of LCT subseq",
			"LCCT",
			4,
		},
		{
			"simple test - find num of LCT subseq",
			"L",
			0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxNumOfLCTSeqAfterOneInsert(tt.input)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("maxNumOfLCTSeqAfterOneInsert() = %v, want %v", got, tt.want)
			}
		})
	}
}

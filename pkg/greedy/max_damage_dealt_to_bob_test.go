package greedy

import "testing"

func Test_minDamage(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		power  int
		damage []int
		health []int
		want   int64
	}{
		{
			"simple test - 1",
			4,
			[]int{1, 2, 3, 4},
			[]int{4, 5, 6, 8},
			39,
		},
		{
			"simple test - 2",
			1,
			[]int{1, 1, 1, 1},
			[]int{1, 2, 3, 4},
			20,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := minDamage(tt.power, tt.damage, tt.health)
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("minDamage() = %v, want %v", got, tt.want)
			}
		})
	}
}

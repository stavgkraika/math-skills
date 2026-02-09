package internal

import "testing"

func TestVariance(t *testing.T) {
	tests := []struct {
		nums []float64
		mean float64
		want float64
	}{
		{[]float64{1, 2, 3, 4, 5}, 3.0, 2.0},
		{[]float64{10, 20, 30}, 20.0, 66.66666666666667},
		{[]float64{5}, 5.0, 0.0},
	}

	for _, tt := range tests {
		got := Variance(tt.nums, tt.mean)
		if got != tt.want {
			t.Errorf("Variance(%v, %v) = %v, want %v", tt.nums, tt.mean, got, tt.want)
		}
	}
}

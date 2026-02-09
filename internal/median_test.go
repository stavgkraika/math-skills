package internal

import "testing"

func TestMedian(t *testing.T) {
	tests := []struct {
		nums []float64
		want float64
	}{
		{[]float64{1, 2, 3, 4, 5}, 3.0},
		{[]float64{1, 2, 3, 4}, 2.5},
		{[]float64{5}, 5.0},
	}

	for _, tt := range tests {
		got := Median(tt.nums)
		if got != tt.want {
			t.Errorf("Median(%v) = %v, want %v", tt.nums, got, tt.want)
		}
	}
}

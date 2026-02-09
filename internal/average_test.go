package internal

import "testing"

func TestAverage(t *testing.T) {
	tests := []struct {
		nums []float64
		want float64
	}{
		{[]float64{1, 2, 3, 4, 5}, 3.0},
		{[]float64{10, 20, 30}, 20.0},
		{[]float64{5}, 5.0},
	}

	for _, tt := range tests {
		got := Average(tt.nums)
		if got != tt.want {
			t.Errorf("Average(%v) = %v, want %v", tt.nums, got, tt.want)
		}
	}
}

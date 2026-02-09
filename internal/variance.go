package internal

func Variance(nums []float64, mean float64) float64 {
	sum := 0.0
	for _, v := range nums {
		diff := v - mean
		sum += diff * diff
	}
	return sum / float64(len(nums))
}

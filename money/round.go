package money

import "math"

func MinorUnits(v float64) int64 {
	if v < 0 {
		return int64(math.Ceil(v - 0.5))
	}
	return int64(math.Floor(v + 0.5))
}
func Total(values []float64) int64 {
	var n int64
	for _, v := range values {
		n += MinorUnits(v)
	}
	return n
}

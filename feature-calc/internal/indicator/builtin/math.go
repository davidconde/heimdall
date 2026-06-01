package builtin

import "math"

// fillNaN returns a slice of length n filled with NaN.
func fillNaN(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	return out
}

// sma is a simple moving average. NaN before warm-up (i < period-1) and
// when period is invalid or exceeds the series length.
func sma(series []float64, period int) []float64 {
	out := fillNaN(len(series))
	if period < 1 || period > len(series) {
		return out
	}
	var window float64
	for i := 0; i < period; i++ {
		window += series[i]
	}
	out[period-1] = window / float64(period)
	for i := period; i < len(series); i++ {
		window += series[i] - series[i-period]
		out[i] = window / float64(period)
	}
	return out
}

// ema is an exponential moving average with α = 2/(period+1), seeded by
// the SMA of the first `period` values. NaN before warm-up.
func ema(series []float64, period int) []float64 {
	out := fillNaN(len(series))
	if period < 1 || period > len(series) {
		return out
	}
	alpha := 2.0 / float64(period+1)
	var seed float64
	for i := 0; i < period; i++ {
		seed += series[i]
	}
	out[period-1] = seed / float64(period)
	for i := period; i < len(series); i++ {
		out[i] = alpha*series[i] + (1-alpha)*out[i-1]
	}
	return out
}

// rollingStdev is population standard deviation over a trailing
// `period` window. NaN before warm-up.
func rollingStdev(series []float64, period int) []float64 {
	out := fillNaN(len(series))
	if period < 1 || period > len(series) {
		return out
	}
	for i := period - 1; i < len(series); i++ {
		var sum float64
		for j := i - period + 1; j <= i; j++ {
			sum += series[j]
		}
		mean := sum / float64(period)
		var sqSum float64
		for j := i - period + 1; j <= i; j++ {
			d := series[j] - mean
			sqSum += d * d
		}
		out[i] = math.Sqrt(sqSum / float64(period))
	}
	return out
}

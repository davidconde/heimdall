package builtin

import (
	"math"
	"testing"
)

const eps = 1e-9

func eqWithNaN(a, b float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return math.Abs(a-b) < eps
}

func sliceEq(t *testing.T, name string, got, want []float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: len = %d, want %d (got=%v)", name, len(got), len(want), got)
	}
	for i := range got {
		if !eqWithNaN(got[i], want[i]) {
			t.Errorf("%s[%d] = %v, want %v (full got=%v)", name, i, got[i], want[i], got)
			return
		}
	}
}

func TestSMA(t *testing.T) {
	nan := math.NaN()
	tests := []struct {
		name   string
		series []float64
		period int
		want   []float64
	}{
		{"constant", []float64{5, 5, 5, 5}, 3, []float64{nan, nan, 5, 5}},
		{"ramp", []float64{1, 2, 3, 4, 5}, 3, []float64{nan, nan, 2, 3, 4}},
		{"period 1", []float64{1, 2, 3}, 1, []float64{1, 2, 3}},
		{"period > len", []float64{1, 2}, 5, []float64{nan, nan}},
		{"period 0 → all NaN", []float64{1, 2, 3}, 0, []float64{nan, nan, nan}},
		{"empty input", []float64{}, 3, []float64{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sliceEq(t, "sma", sma(tt.series, tt.period), tt.want)
		})
	}
}

func TestEMA(t *testing.T) {
	nan := math.NaN()

	// Constant series: SMA seed is the constant, every subsequent EMA point
	// is α*c + (1-α)*c = c.
	t.Run("constant", func(t *testing.T) {
		got := ema([]float64{7, 7, 7, 7, 7}, 3)
		sliceEq(t, "ema", got, []float64{nan, nan, 7, 7, 7})
	})

	// Hand-computed (period=3, α=0.5):
	//   seed at i=2: SMA(1,2,3) = 2
	//   i=3: 0.5*4 + 0.5*2 = 3
	//   i=4: 0.5*5 + 0.5*3 = 4
	t.Run("ramp period 3", func(t *testing.T) {
		got := ema([]float64{1, 2, 3, 4, 5}, 3)
		sliceEq(t, "ema", got, []float64{nan, nan, 2, 3, 4})
	})

	t.Run("period > len → all NaN", func(t *testing.T) {
		got := ema([]float64{1, 2}, 5)
		sliceEq(t, "ema", got, []float64{nan, nan})
	})

	t.Run("period 1 ≡ series", func(t *testing.T) {
		// α = 1, seed = series[0], every step copies the new value.
		got := ema([]float64{3, 1, 4, 1, 5}, 1)
		sliceEq(t, "ema", got, []float64{3, 1, 4, 1, 5})
	})
}

func TestRollingStdev(t *testing.T) {
	nan := math.NaN()

	t.Run("constant → 0 once warmed", func(t *testing.T) {
		got := rollingStdev([]float64{5, 5, 5, 5}, 3)
		sliceEq(t, "std", got, []float64{nan, nan, 0, 0})
	})

	// Population stdev of [1,2,3] = sqrt(2/3); of [2,3,4] = sqrt(2/3); ...
	t.Run("ramp period 3 (population)", func(t *testing.T) {
		s := math.Sqrt(2.0 / 3.0)
		got := rollingStdev([]float64{1, 2, 3, 4, 5}, 3)
		sliceEq(t, "std", got, []float64{nan, nan, s, s, s})
	})

	t.Run("period > len → all NaN", func(t *testing.T) {
		got := rollingStdev([]float64{1, 2}, 5)
		sliceEq(t, "std", got, []float64{nan, nan})
	})
}

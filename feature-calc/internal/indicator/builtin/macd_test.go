package builtin

import (
	"math"
	"strings"
	"testing"

	"github.com/dcm/heimdall/feature-calc/internal/indicator"
)

// runMACD runs the indicator and returns (line, signal, hist) columns.
func runMACD(t *testing.T, closes []float64, fast, slow, signal int) (l, s, h []float64) {
	t.Helper()
	params := []indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: closes},
		indicator.IntParameter{ParamName: "fast", Value: fast},
		indicator.IntParameter{ParamName: "slow", Value: slow},
		indicator.IntParameter{ParamName: "signal", Value: signal},
	}
	res, err := (macd{}).Run(params)
	if err != nil {
		t.Fatalf("macd.Run err: %v", err)
	}
	cols := res.Columns()
	if len(cols) != 3 {
		t.Fatalf("macd.Run cols = %d, want 3", len(cols))
	}
	return cols[0].Values, cols[1].Values, cols[2].Values
}

func TestMACD_ColumnNames(t *testing.T) {
	res, err := (macd{}).Run([]indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: []float64{1, 2, 3}},
	})
	if err != nil {
		t.Fatal(err)
	}
	cols := res.Columns()
	want := []string{"macd_line", "macd_signal", "macd_hist"}
	for i, c := range cols {
		if c.Name != want[i] {
			t.Errorf("col[%d].Name = %q, want %q", i, c.Name, want[i])
		}
	}
}

func TestMACD_RejectFastGteSlow(t *testing.T) {
	_, err := (macd{}).Run([]indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: []float64{1, 2, 3}},
		indicator.IntParameter{ParamName: "fast", Value: 26},
		indicator.IntParameter{ParamName: "slow", Value: 26},
	})
	if err == nil || !strings.Contains(err.Error(), "fast") {
		t.Fatalf("want fast<slow error, got %v", err)
	}
}

func TestMACD_RejectNonPositivePeriod(t *testing.T) {
	_, err := (macd{}).Run([]indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: []float64{1}},
		indicator.IntParameter{ParamName: "fast", Value: 0},
	})
	if err == nil || !strings.Contains(err.Error(), "fast") {
		t.Fatalf("want non-positive-period error, got %v", err)
	}
}

func TestMACD_MissingClosesIsError(t *testing.T) {
	_, err := (macd{}).Run(nil)
	if err == nil || !strings.Contains(err.Error(), "closes") {
		t.Fatalf("want missing-closes error, got %v", err)
	}
}

func TestMACD_ConstantSeriesIsZero(t *testing.T) {
	// Constant 5s. EMAs all converge to 5; line = 0, signal = 0, hist = 0
	// once warmed (slow-1=2 for line, slow+signal-2=3 for signal/hist).
	nan := math.NaN()
	line, sig, hist := runMACD(t, []float64{5, 5, 5, 5, 5, 5, 5, 5, 5, 5}, 2, 3, 2)
	sliceEq(t, "line", line, []float64{nan, nan, 0, 0, 0, 0, 0, 0, 0, 0})
	sliceEq(t, "signal", sig, []float64{nan, nan, nan, 0, 0, 0, 0, 0, 0, 0})
	sliceEq(t, "hist", hist, []float64{nan, nan, nan, 0, 0, 0, 0, 0, 0, 0})
}

func TestMACD_LinearRampClosedForm(t *testing.T) {
	// For a constant-slope ramp, EMAs are linear with a constant lag of
	// (period-1)/2 once warmed. Difference of two linear functions is a
	// constant, so macd_line is exactly (slow-fast)/2 from i=slow-1 on.
	// fast=2 slow=3 signal=2: lag_fast=0.5, lag_slow=1.0, line=0.5 forever.
	// signal EMA over the (constant) line series collapses back to 0.5.
	// hist = line - signal = 0 once signal warms (at i=3).
	nan := math.NaN()
	closes := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	line, sig, hist := runMACD(t, closes, 2, 3, 2)

	sliceEq(t, "line", line,
		[]float64{nan, nan, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5})
	sliceEq(t, "signal", sig,
		[]float64{nan, nan, nan, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 0.5})
	sliceEq(t, "hist", hist,
		[]float64{nan, nan, nan, 0, 0, 0, 0, 0, 0, 0})
}

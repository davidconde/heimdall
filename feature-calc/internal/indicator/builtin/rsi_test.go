package builtin

import (
	"math"
	"strings"
	"testing"

	"github.com/dcm/heimdall/feature-calc/internal/indicator"
)

// runRSI is a small helper that runs the indicator and returns the first
// column's values; fails the test on error or missing column.
func runRSI(t *testing.T, closes []float64, period int) []float64 {
	t.Helper()
	params := []indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: closes},
		indicator.IntParameter{ParamName: "period", Value: period},
	}
	res, err := (rsi{}).Run(params)
	if err != nil {
		t.Fatalf("rsi.Run err: %v", err)
	}
	cols := res.Columns()
	if len(cols) != 1 {
		t.Fatalf("rsi.Run cols = %d, want 1", len(cols))
	}
	return cols[0].Values
}

func TestRSI_ColumnName(t *testing.T) {
	res, err := (rsi{}).Run([]indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: []float64{1, 2, 3, 4}},
		indicator.IntParameter{ParamName: "period", Value: 7},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Columns()[0].Name; got != "rsi_7" {
		t.Errorf("col name = %q, want rsi_7", got)
	}
}

func TestRSI_DefaultPeriodIs14(t *testing.T) {
	res, err := (rsi{}).Run([]indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: []float64{1, 2, 3, 4}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Columns()[0].Name; got != "rsi_14" {
		t.Errorf("col name = %q, want rsi_14", got)
	}
}

func TestRSI_MissingClosesIsError(t *testing.T) {
	_, err := (rsi{}).Run(nil)
	if err == nil || !strings.Contains(err.Error(), "closes") {
		t.Fatalf("want missing-closes error, got %v", err)
	}
}

func TestRSI_InvalidPeriodIsError(t *testing.T) {
	_, err := (rsi{}).Run([]indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: []float64{1}},
		indicator.IntParameter{ParamName: "period", Value: 0},
	})
	if err == nil || !strings.Contains(err.Error(), "period") {
		t.Fatalf("want invalid-period error, got %v", err)
	}
}

func TestRSI_ConstantSeriesIs100(t *testing.T) {
	nan := math.NaN()
	// avgLoss == 0 branch must return 100 (avoid division by zero).
	got := runRSI(t, []float64{5, 5, 5, 5, 5}, 2)
	sliceEq(t, "rsi", got, []float64{nan, nan, 100, 100, 100})
}

func TestRSI_StrictlyIncreasingIs100(t *testing.T) {
	nan := math.NaN()
	got := runRSI(t, []float64{1, 2, 3, 4, 5}, 2)
	sliceEq(t, "rsi", got, []float64{nan, nan, 100, 100, 100})
}

func TestRSI_HandComputedAlternating(t *testing.T) {
	// Hand calculation against Wilder smoothing (period=2):
	//   series      10 11 10 11 10 11 10
	//   gain         -  1  0  1  0  1  0
	//   loss         -  0  1  0  1  0  1
	//   avgGain@i=2: (1+0)/2 = 0.5
	//   avgLoss@i=2: (0+1)/2 = 0.5     → RSI=50
	//   i=3: avgG=0.75 avgL=0.25       → RS=3,    RSI=75
	//   i=4: avgG=0.375 avgL=0.625     → RS=0.6,  RSI=37.5
	//   i=5: avgG=0.6875 avgL=0.3125   → RS=2.2,  RSI=68.75
	//   i=6: avgG=0.34375 avgL=0.65625 → RS=0.52, RSI=34.375
	nan := math.NaN()
	want := []float64{nan, nan, 50.0, 75.0, 37.5, 68.75, 34.375}
	got := runRSI(t, []float64{10, 11, 10, 11, 10, 11, 10}, 2)
	sliceEq(t, "rsi", got, want)
}

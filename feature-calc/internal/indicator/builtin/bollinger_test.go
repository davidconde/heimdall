package builtin

import (
	"math"
	"strings"
	"testing"

	"github.com/dcm/heimdall/feature-calc/internal/indicator"
)

func runBollinger(t *testing.T, closes []float64, period int, k float64) (u, m, l []float64) {
	t.Helper()
	params := []indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: closes},
		indicator.IntParameter{ParamName: "period", Value: period},
		indicator.FloatParameter{ParamName: "stddev", Value: k},
	}
	res, err := (bollinger{}).Run(params)
	if err != nil {
		t.Fatalf("bollinger.Run err: %v", err)
	}
	cols := res.Columns()
	if len(cols) != 3 {
		t.Fatalf("bollinger.Run cols = %d, want 3", len(cols))
	}
	return cols[0].Values, cols[1].Values, cols[2].Values
}

func TestBollinger_ColumnNames(t *testing.T) {
	res, err := (bollinger{}).Run([]indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: []float64{1, 2, 3}},
	})
	if err != nil {
		t.Fatal(err)
	}
	cols := res.Columns()
	want := []string{"bb_upper", "bb_middle", "bb_lower"}
	for i, c := range cols {
		if c.Name != want[i] {
			t.Errorf("col[%d].Name = %q, want %q", i, c.Name, want[i])
		}
	}
}

func TestBollinger_MissingClosesIsError(t *testing.T) {
	_, err := (bollinger{}).Run(nil)
	if err == nil || !strings.Contains(err.Error(), "closes") {
		t.Fatalf("want missing-closes error, got %v", err)
	}
}

func TestBollinger_InvalidPeriodIsError(t *testing.T) {
	_, err := (bollinger{}).Run([]indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: []float64{1, 2, 3}},
		indicator.IntParameter{ParamName: "period", Value: 0},
	})
	if err == nil || !strings.Contains(err.Error(), "period") {
		t.Fatalf("want invalid-period error, got %v", err)
	}
}

func TestBollinger_ConstantSeriesCollapses(t *testing.T) {
	// stdev is 0 once warmed → upper == middle == lower == constant.
	nan := math.NaN()
	upper, mid, lower := runBollinger(t, []float64{7, 7, 7, 7, 7}, 3, 2)
	sliceEq(t, "upper", upper, []float64{nan, nan, 7, 7, 7})
	sliceEq(t, "middle", mid, []float64{nan, nan, 7, 7, 7})
	sliceEq(t, "lower", lower, []float64{nan, nan, 7, 7, 7})
}

func TestBollinger_HandComputedRamp(t *testing.T) {
	// series=[10,12,14,16] period=3 k=2.
	// Window means 12 and 14; population stdev = sqrt((4+0+4)/3) = sqrt(8/3).
	nan := math.NaN()
	s := math.Sqrt(8.0 / 3.0)
	upper, mid, lower := runBollinger(t, []float64{10, 12, 14, 16}, 3, 2)
	sliceEq(t, "upper", upper, []float64{nan, nan, 12 + 2*s, 14 + 2*s})
	sliceEq(t, "middle", mid, []float64{nan, nan, 12, 14})
	sliceEq(t, "lower", lower, []float64{nan, nan, 12 - 2*s, 14 - 2*s})
}

func TestBollinger_DefaultStddevIs2(t *testing.T) {
	// No stddev parameter → falls back to 2.0. Compare against an explicit
	// k=2 run on the same series.
	params := []indicator.IndicatorParameter{
		indicator.FloatSeriesParameter{ParamName: "closes", Series: []float64{1, 3, 5, 7}},
		indicator.IntParameter{ParamName: "period", Value: 3},
	}
	res, err := (bollinger{}).Run(params)
	if err != nil {
		t.Fatal(err)
	}
	upper, _, lower := runBollinger(t, []float64{1, 3, 5, 7}, 3, 2)
	for i := range upper {
		if !eqWithNaN(res.Columns()[0].Values[i], upper[i]) ||
			!eqWithNaN(res.Columns()[2].Values[i], lower[i]) {
			t.Fatalf("default stddev path diverged from explicit k=2 at i=%d", i)
		}
	}
}

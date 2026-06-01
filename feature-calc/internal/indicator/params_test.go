package indicator

import (
	"reflect"
	"strings"
	"testing"
)

func TestFloatSeries(t *testing.T) {
	closes := []float64{1, 2, 3}
	params := []IndicatorParameter{
		IntParameter{ParamName: "period", Value: 14},
		FloatSeriesParameter{ParamName: "closes", Series: closes},
	}

	got, err := FloatSeries(params, "closes")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(got, closes) {
		t.Errorf("series = %v, want %v", got, closes)
	}
}

func TestFloatSeries_Missing(t *testing.T) {
	_, err := FloatSeries(nil, "closes")
	if err == nil || !strings.Contains(err.Error(), "not provided") {
		t.Fatalf("want 'not provided' error, got %v", err)
	}
}

func TestFloatSeries_WrongType(t *testing.T) {
	params := []IndicatorParameter{IntParameter{ParamName: "closes", Value: 1}}
	_, err := FloatSeries(params, "closes")
	if err == nil || !strings.Contains(err.Error(), "expected float series") {
		t.Fatalf("want type-mismatch error, got %v", err)
	}
}

func TestInt_DefaultWhenMissing(t *testing.T) {
	if got := Int(nil, "period", 14); got != 14 {
		t.Errorf("got %d, want default 14", got)
	}
}

func TestInt_ReadsValue(t *testing.T) {
	params := []IndicatorParameter{IntParameter{ParamName: "period", Value: 26}}
	if got := Int(params, "period", 14); got != 26 {
		t.Errorf("got %d, want 26", got)
	}
}

func TestInt_DefaultOnWrongType(t *testing.T) {
	// A float param under the same name does not satisfy IntParameter;
	// caller-provided default wins.
	params := []IndicatorParameter{FloatParameter{ParamName: "period", Value: 9.0}}
	if got := Int(params, "period", 7); got != 7 {
		t.Errorf("got %d, want default 7 on type mismatch", got)
	}
}

func TestFloat_DefaultWhenMissing(t *testing.T) {
	if got := Float(nil, "stddev", 2.0); got != 2.0 {
		t.Errorf("got %v, want 2.0", got)
	}
}

func TestFloat_ReadsValue(t *testing.T) {
	params := []IndicatorParameter{FloatParameter{ParamName: "stddev", Value: 3.0}}
	if got := Float(params, "stddev", 2.0); got != 3.0 {
		t.Errorf("got %v, want 3.0", got)
	}
}

func TestNewResult_RoundTrip(t *testing.T) {
	a := ResultColumn{Name: "a", Values: []float64{1, 2, 3}}
	b := ResultColumn{Name: "b", Values: []float64{4, 5, 6}}
	r := NewResult(a, b)
	if got := r.Columns(); !reflect.DeepEqual(got, []ResultColumn{a, b}) {
		t.Errorf("columns = %v", got)
	}
}

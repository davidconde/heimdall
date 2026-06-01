// Package indicator defines the contract for technical indicators
// (RSI, MACD, Bollinger, …) and the registry that maps algo names to
// implementations.
//
// An Indicator consumes a set of named input parameters (series and
// scalars) and produces a set of named output columns. All output
// columns in an IndicatorResult MUST be the same length as the input
// series; bars without enough history MUST be filled with math.NaN.
package indicator

// Indicator computes one or more feature columns from a set of inputs.
type Indicator interface {
	Description() string
	Run(params []IndicatorParameter) (IndicatorResult, error)
}

// IndicatorParameter is one named input to an indicator. Concrete types
// (FloatSeriesParameter, IntParameter, FloatParameter) live in params.go.
type IndicatorParameter interface {
	Name() string
}

// IndicatorResult is the set of feature columns produced by one
// Indicator.Run call. Every ResultColumn has the same length as the
// driving input series; warm-up positions use math.NaN.
type IndicatorResult interface {
	Columns() []ResultColumn
}

// ResultColumn is one named output column.
type ResultColumn struct {
	Name   string
	Values []float64
}

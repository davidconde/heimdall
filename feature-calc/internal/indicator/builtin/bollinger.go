package builtin

import (
	"fmt"
	"math"

	"github.com/dcm/heimdall/feature-calc/internal/indicator"
)

type bollinger struct{}

func (bollinger) Description() string { return "Bollinger Bands (20, 2)" }

func (bollinger) Run(params []indicator.IndicatorParameter) (indicator.IndicatorResult, error) {
	closes, err := indicator.FloatSeries(params, "closes")
	if err != nil {
		return nil, fmt.Errorf("bollinger: %w", err)
	}
	period := indicator.Int(params, "period", 20)
	if period < 1 {
		return nil, fmt.Errorf("bollinger: period must be >= 1, got %d", period)
	}
	k := indicator.Float(params, "stddev", 2.0)

	mid := sma(closes, period)
	sd := rollingStdev(closes, period)
	upper := make([]float64, len(closes))
	lower := make([]float64, len(closes))
	for i := range closes {
		if math.IsNaN(mid[i]) || math.IsNaN(sd[i]) {
			upper[i] = math.NaN()
			lower[i] = math.NaN()
			continue
		}
		upper[i] = mid[i] + k*sd[i]
		lower[i] = mid[i] - k*sd[i]
	}
	return indicator.NewResult(
		indicator.ResultColumn{Name: "bb_upper", Values: upper},
		indicator.ResultColumn{Name: "bb_middle", Values: mid},
		indicator.ResultColumn{Name: "bb_lower", Values: lower},
	), nil
}

package builtin

import (
	"fmt"

	"github.com/dcm/heimdall/feature-calc/internal/indicator"
)

type rsi struct{}

func (rsi) Description() string { return "Wilder's Relative Strength Index" }

func (rsi) Run(params []indicator.IndicatorParameter) (indicator.IndicatorResult, error) {
	closes, err := indicator.FloatSeries(params, "closes")
	if err != nil {
		return nil, fmt.Errorf("rsi: %w", err)
	}
	period := indicator.Int(params, "period", 14)
	if period < 1 {
		return nil, fmt.Errorf("rsi: period must be >= 1, got %d", period)
	}
	values := computeRSI(closes, period)
	return indicator.NewResult(indicator.ResultColumn{
		Name:   fmt.Sprintf("rsi_%d", period),
		Values: values,
	}), nil
}

// computeRSI implements Wilder's RSI: SMA seed of gains/losses over the
// first `period` deltas, then Wilder smoothing for subsequent bars.
// Returns NaN for bars 0..period-1 (insufficient history).
func computeRSI(closes []float64, period int) []float64 {
	out := fillNaN(len(closes))
	if period < 1 || period+1 > len(closes) {
		return out
	}
	var sumGain, sumLoss float64
	for i := 1; i <= period; i++ {
		delta := closes[i] - closes[i-1]
		if delta > 0 {
			sumGain += delta
		} else {
			sumLoss += -delta
		}
	}
	avgGain := sumGain / float64(period)
	avgLoss := sumLoss / float64(period)
	out[period] = rsiFrom(avgGain, avgLoss)

	for i := period + 1; i < len(closes); i++ {
		delta := closes[i] - closes[i-1]
		gain, loss := 0.0, 0.0
		if delta > 0 {
			gain = delta
		} else {
			loss = -delta
		}
		avgGain = (avgGain*float64(period-1) + gain) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + loss) / float64(period)
		out[i] = rsiFrom(avgGain, avgLoss)
	}
	return out
}

func rsiFrom(avgGain, avgLoss float64) float64 {
	if avgLoss == 0 {
		return 100
	}
	rs := avgGain / avgLoss
	return 100 - 100/(1+rs)
}

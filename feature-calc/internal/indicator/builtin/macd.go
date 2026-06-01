package builtin

import (
	"fmt"
	"math"

	"github.com/dcm/heimdall/feature-calc/internal/indicator"
)

type macd struct{}

func (macd) Description() string {
	return "Moving Average Convergence Divergence (12,26,9)"
}

func (macd) Run(params []indicator.IndicatorParameter) (indicator.IndicatorResult, error) {
	closes, err := indicator.FloatSeries(params, "closes")
	if err != nil {
		return nil, fmt.Errorf("macd: %w", err)
	}
	fast := indicator.Int(params, "fast", 12)
	slow := indicator.Int(params, "slow", 26)
	signal := indicator.Int(params, "signal", 9)
	if fast < 1 {
		return nil, fmt.Errorf("macd: fast must be >= 1, got %d", fast)
	}
	if slow < 1 {
		return nil, fmt.Errorf("macd: slow must be >= 1, got %d", slow)
	}
	if signal < 1 {
		return nil, fmt.Errorf("macd: signal must be >= 1, got %d", signal)
	}
	if fast >= slow {
		return nil, fmt.Errorf("macd: fast (%d) must be < slow (%d)", fast, slow)
	}
	line, sig, hist := computeMACD(closes, fast, slow, signal)
	return indicator.NewResult(
		indicator.ResultColumn{Name: "macd_line", Values: line},
		indicator.ResultColumn{Name: "macd_signal", Values: sig},
		indicator.ResultColumn{Name: "macd_hist", Values: hist},
	), nil
}

// computeMACD returns (line, signal, hist), each of length len(closes).
// line is fast-EMA minus slow-EMA, NaN before slow warm-up. signal is
// the EMA of the non-NaN tail of line with period=signal, NaN before
// it has enough history. hist is line - signal where both are non-NaN.
func computeMACD(closes []float64, fast, slow, signal int) (line, sig, hist []float64) {
	n := len(closes)
	line = fillNaN(n)
	sig = fillNaN(n)
	hist = fillNaN(n)
	if n == 0 {
		return
	}

	fastEMA := ema(closes, fast)
	slowEMA := ema(closes, slow)

	startLine := slow - 1
	if startLine < 0 {
		startLine = 0
	}
	if startLine >= n {
		return
	}
	for i := startLine; i < n; i++ {
		if !math.IsNaN(fastEMA[i]) && !math.IsNaN(slowEMA[i]) {
			line[i] = fastEMA[i] - slowEMA[i]
		}
	}

	// signal EMA over the (potentially shorter) non-NaN tail of line.
	tail := line[startLine:]
	signalTail := ema(tail, signal)
	for i, v := range signalTail {
		sig[startLine+i] = v
	}

	for i := 0; i < n; i++ {
		if !math.IsNaN(line[i]) && !math.IsNaN(sig[i]) {
			hist[i] = line[i] - sig[i]
		}
	}
	return
}

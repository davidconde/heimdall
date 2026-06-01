// Package builtin registers the indicators that ship with feature-calc.
// Import for side effects:
//
//	import _ "github.com/dcm/heimdall/feature-calc/internal/indicator/builtin"
package builtin

import "github.com/dcm/heimdall/feature-calc/internal/indicator"

func init() {
	indicator.Register("rsi", func() (indicator.Indicator, error) { return rsi{}, nil })
	indicator.Register("macd", func() (indicator.Indicator, error) { return macd{}, nil })
	indicator.Register("bollinger", func() (indicator.Indicator, error) { return bollinger{}, nil })
}

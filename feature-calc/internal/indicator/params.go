package indicator

import "fmt"

// FloatSeriesParameter carries a vector input (e.g. close prices).
type FloatSeriesParameter struct {
	ParamName string
	Series    []float64
}

func (p FloatSeriesParameter) Name() string { return p.ParamName }

// IntParameter carries a scalar integer input (e.g. period).
type IntParameter struct {
	ParamName string
	Value     int
}

func (p IntParameter) Name() string { return p.ParamName }

// FloatParameter carries a scalar float input (e.g. stddev multiplier).
type FloatParameter struct {
	ParamName string
	Value     float64
}

func (p FloatParameter) Name() string { return p.ParamName }

// FloatSeries looks up a required FloatSeriesParameter by name.
func FloatSeries(params []IndicatorParameter, name string) ([]float64, error) {
	for _, p := range params {
		if p.Name() != name {
			continue
		}
		fs, ok := p.(FloatSeriesParameter)
		if !ok {
			return nil, fmt.Errorf("parameter %q: expected float series, got %T", name, p)
		}
		return fs.Series, nil
	}
	return nil, fmt.Errorf("parameter %q: not provided", name)
}

// Int looks up an IntParameter by name, falling back to def.
func Int(params []IndicatorParameter, name string, def int) int {
	for _, p := range params {
		if p.Name() != name {
			continue
		}
		if ip, ok := p.(IntParameter); ok {
			return ip.Value
		}
	}
	return def
}

// Float looks up a FloatParameter by name, falling back to def.
func Float(params []IndicatorParameter, name string, def float64) float64 {
	for _, p := range params {
		if p.Name() != name {
			continue
		}
		if fp, ok := p.(FloatParameter); ok {
			return fp.Value
		}
	}
	return def
}

package indicator

type indicatorResult struct{ cols []ResultColumn }

func (r indicatorResult) Columns() []ResultColumn { return r.cols }

// NewResult wraps a set of named output columns as an IndicatorResult.
func NewResult(cols ...ResultColumn) IndicatorResult {
	return indicatorResult{cols: cols}
}

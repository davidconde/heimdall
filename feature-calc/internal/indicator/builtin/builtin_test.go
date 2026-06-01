package builtin

import (
	"testing"

	"github.com/dcm/heimdall/feature-calc/internal/indicator"
)

func TestBuiltinRegistersAllAlgos(t *testing.T) {
	for _, name := range []string{"rsi", "macd", "bollinger"} {
		f, ok := indicator.Get(name)
		if !ok {
			t.Errorf("indicator %q not registered", name)
			continue
		}
		ind, err := f()
		if err != nil {
			t.Errorf("indicator %q factory error: %v", name, err)
			continue
		}
		if ind.Description() == "" {
			t.Errorf("indicator %q description is empty", name)
		}
	}
}

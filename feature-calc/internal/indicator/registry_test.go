package indicator

import (
	"reflect"
	"testing"
)

type stubIndicator struct{ desc string }

func (s stubIndicator) Description() string { return s.desc }
func (s stubIndicator) Run([]IndicatorParameter) (IndicatorResult, error) {
	return NewResult(), nil
}

// resetRegistry clears global state so the tests below don't bleed into
// builtin/init or each other.
func resetRegistry(t *testing.T) {
	t.Helper()
	regMu.Lock()
	defer regMu.Unlock()
	prev := registry
	registry = map[string]Factory{}
	t.Cleanup(func() {
		regMu.Lock()
		defer regMu.Unlock()
		registry = prev
	})
}

func TestRegistry_RegisterAndGet(t *testing.T) {
	resetRegistry(t)

	Register("stub", func() (Indicator, error) { return stubIndicator{desc: "s"}, nil })

	f, ok := Get("stub")
	if !ok {
		t.Fatal("Get('stub') = !ok")
	}
	ind, err := f()
	if err != nil {
		t.Fatalf("factory err: %v", err)
	}
	if ind.Description() != "s" {
		t.Errorf("desc = %q", ind.Description())
	}
}

func TestRegistry_GetUnknown(t *testing.T) {
	resetRegistry(t)
	if _, ok := Get("nope"); ok {
		t.Error("Get('nope') = ok, want !ok")
	}
}

func TestRegistry_DuplicatePanics(t *testing.T) {
	resetRegistry(t)
	Register("stub", func() (Indicator, error) { return stubIndicator{}, nil })

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on duplicate registration")
		}
	}()
	Register("stub", func() (Indicator, error) { return stubIndicator{}, nil })
}

func TestRegistry_NamesSorted(t *testing.T) {
	resetRegistry(t)
	Register("c", func() (Indicator, error) { return stubIndicator{}, nil })
	Register("a", func() (Indicator, error) { return stubIndicator{}, nil })
	Register("b", func() (Indicator, error) { return stubIndicator{}, nil })

	if got := Names(); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("Names() = %v", got)
	}
}

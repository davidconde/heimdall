package calculate

import (
	"sort"
	"strings"
	"testing"
)

func columnNames(t *testing.T, names []string) []string {
	t.Helper()
	schema, err := buildSchema(names)
	if err != nil {
		t.Fatalf("buildSchema(%v): %v", names, err)
	}
	cols := schema.Columns()
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = c[0]
	}
	return out
}

func TestBuildSchema_IncludesAllExtendedBarColumnsAndIndicators(t *testing.T) {
	got := columnNames(t, []string{"rsi_14", "macd_line"})

	want := []string{
		"bb_unused_canary", // intentionally absent; loop below skips it
		"cik", "close", "composite_figi",
		"ff_cat", "ff_subcat",
		"high", "low", "macd_line", "market_cap", "name",
		"open", "rsi_14",
		"share_class_figi", "ticker", "transactions", "volume",
		"window_start",
	}
	have := map[string]bool{}
	for _, n := range got {
		have[n] = true
	}
	for _, n := range want {
		if n == "bb_unused_canary" {
			continue
		}
		if !have[n] {
			t.Errorf("schema missing column %q (have=%v)", n, got)
		}
	}
}

func TestBuildSchema_AlphabeticalOrder(t *testing.T) {
	got := columnNames(t, []string{"alpha_test", "zeta_test"})
	if !sort.StringsAreSorted(got) {
		t.Errorf("columns not alphabetically sorted: %v", got)
	}
	if got[0] != "alpha_test" {
		t.Errorf("first column = %q, want alpha_test", got[0])
	}
	if last := got[len(got)-1]; last != "zeta_test" {
		t.Errorf("last column = %q, want zeta_test", last)
	}
}

func TestBuildSchema_DuplicateRejected(t *testing.T) {
	_, err := buildSchema([]string{"ticker"})
	if err == nil || !strings.Contains(err.Error(), "ticker") {
		t.Fatalf("want collision error mentioning ticker, got %v", err)
	}
}

func TestBuildSchema_NoIndicatorColumnsIsValid(t *testing.T) {
	got := columnNames(t, nil)
	if len(got) != 15 {
		t.Errorf("ExtendedBar column count = %d, want 15", len(got))
	}
}

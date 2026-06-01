package algo

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"single", "macd", []string{"macd"}},
		{"multiple", "macd,rsi,wma", []string{"macd", "rsi", "wma"}},
		{"whitespace trimmed", " macd , rsi ,wma ", []string{"macd", "rsi", "wma"}},
		{"empty entries dropped", "macd,,rsi,", []string{"macd", "rsi"}},
		{"whitespace-only entries dropped", "macd, ,rsi", []string{"macd", "rsi"}},
		{"empty string", "", nil},
		{"only commas", ",,,", nil},
		{"only whitespace", "   ", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Parse(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	// Placeholder: Validate currently returns true for any input.
	// Replace these once real per-algo validation lands.
	tests := []struct {
		name  string
		algos []string
	}{
		{"single", []string{"macd"}},
		{"multiple", []string{"macd", "rsi", "wma"}},
		{"empty", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Validate(tt.algos); !got {
				t.Errorf("Validate(%v) = false, want true", tt.algos)
			}
		})
	}
}

// Package algo parses and validates the set of feature-calculation
// algorithms requested on the command line.
package algo

import "strings"

// Parse splits a comma-separated algo list, trims whitespace around each
// entry, and drops empty entries. Returns nil when the input contains no
// non-empty entries.
func Parse(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Validate reports whether every algo in the list is supported.
// Implementation is a placeholder — always true for now.
func Validate(algos []string) bool {
	return true
}

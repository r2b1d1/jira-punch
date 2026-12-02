package main

import "testing"

func TestParseLoggedHours(t *testing.T) {
	tests := map[string]float64{
		"":      0,
		"1h":    1,
		"2.5h":  2.5,
		"0.25h": 0.25,
		"3":     3,
		"abc":   0,
		"h":     0,
	}
	for in, want := range tests {
		if got := parseLoggedHours(in); got != want {
			t.Errorf("parseLoggedHours(%q) = %v, want %v", in, got, want)
		}
	}
}

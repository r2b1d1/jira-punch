package main

import "testing"

func TestParseDurationSeconds(t *testing.T) {
	tests := map[string]int{
		"":        0,
		"1h":      3600,
		"30m":     1800,
		"1d":      8 * 3600,
		"1w":      5 * 8 * 3600,
		"1d 4h":   12 * 3600,
		"2h 30m":  9000,
		"1.5h":    5400,
		"garbage": 0,
	}
	for in, want := range tests {
		if got := parseDurationSeconds(in); got != want {
			t.Errorf("parseDurationSeconds(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestFormatDurationSeconds(t *testing.T) {
	tests := map[int]string{
		0:         "0h",
		-5:        "0h",
		3600:      "1h",
		8 * 3600:  "1d",
		12 * 3600: "1d 4h",
	}
	for in, want := range tests {
		if got := formatDurationSeconds(in); got != want {
			t.Errorf("formatDurationSeconds(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestReduceEstimate(t *testing.T) {
	if got := reduceEstimate("1d", 4*3600); got != "4h" {
		t.Errorf("got %q, want 4h", got)
	}
	if got := reduceEstimate("2h", 5*3600); got != "0h" {
		t.Errorf("estimate must not go negative, got %q", got)
	}
}

func TestPaginate(t *testing.T) {
	issues := []mockIssue{{Key: "A"}, {Key: "B"}, {Key: "C"}}
	if got := paginateIssues(issues, 1, 1); len(got) != 1 || got[0].Key != "B" {
		t.Errorf("paginateIssues page = %+v", got)
	}
	if got := paginateIssues(issues, 5, 10); len(got) != 0 {
		t.Errorf("out-of-range start should be empty, got %+v", got)
	}
	if got := paginateIssues(issues, 0, 10); len(got) != 3 {
		t.Errorf("oversized page should return all, got %d", len(got))
	}
}

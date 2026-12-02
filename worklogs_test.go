package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeDuration(t *testing.T) {
	tests := map[string]string{
		"":              "",
		"   ":           "",
		"2h":            "2h",
		"2j":            "2d",
		"1 semaine":     "1w",
		"2 semaines":    "2w",
		"3 heures":      "3h",
		"30 minutes":    "30m",
		"30 min":        "30m",
		"1,5h":          "1.5h",
		"1j 4h":         "1d 4h",
		"1 jour 30 min": "1d 30m",
		"1W 2D":         "1w 2d",
		"abc":           "abc",
	}
	for in, want := range tests {
		if got := normalizeDuration(in); got != want {
			t.Errorf("normalizeDuration(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatHours(t *testing.T) {
	tests := map[float64]string{0: "0h", 1: "1h", 1.5: "1.5h", 0.25: "0.25h", 8: "8h"}
	for in, want := range tests {
		if got := formatHours(in); got != want {
			t.Errorf("formatHours(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestParseDateRange(t *testing.T) {
	start, end, err := parseDateRange("2026-03-02", "2026-03-08")
	if err != nil {
		t.Fatal(err)
	}
	if start.Format("2006-01-02 15:04:05") != "2026-03-02 00:00:00" {
		t.Errorf("start = %v", start)
	}
	if end.Format("2006-01-02 15:04:05") != "2026-03-08 23:59:59" {
		t.Errorf("end must be the last second of the end day, got %v", end)
	}

	for _, c := range [][2]string{{"nope", "2026-03-08"}, {"2026-03-02", "2026-13-40"}, {"", ""}} {
		if _, _, err := parseDateRange(c[0], c[1]); err == nil {
			t.Errorf("parseDateRange(%q, %q) should fail", c[0], c[1])
		}
	}
}

func TestAggregateWorklogs(t *testing.T) {
	start, end, err := parseDateRange("2026-03-02", "2026-03-08")
	if err != nil {
		t.Fatal(err)
	}
	mk := func(id, key, started string, secs int, comment string) jiraWorklogEntry {
		return jiraWorklogEntry{
			ID:               id,
			Author:           jiraWorklogAuthor{Key: key},
			Started:          started,
			TimeSpentSeconds: secs,
			Comment:          comment,
		}
	}
	entries := []jiraWorklogEntry{
		mk("1", "me", "2026-03-02T09:00:00.000+0000", 3600, "single"),
		mk("2", "me", "2026-03-03T09:00:00.000+0000", 3600, "a"),
		mk("3", "me", "2026-03-03T14:00:00.000+0000", 5400, "b"),
		mk("4", "someone-else", "2026-03-04T09:00:00.000+0000", 3600, "other user"),
		mk("5", "me", "2026-02-27T09:00:00.000+0000", 3600, "before range"),
		mk("6", "me", "2026-03-20T09:00:00.000+0000", 3600, "after range"),
		mk("7", "me", "garbage", 3600, "bad date"),
	}

	got := aggregateWorklogs(entries, "me", start, end)

	if len(got) != 2 {
		t.Fatalf("want 2 days, got %d: %+v", len(got), got)
	}
	single := got["2026-03-02"]
	if single.Hours != "1h" || single.WorklogID != "1" || single.Comment != "single" {
		t.Errorf("single-entry day = %+v", single)
	}
	multi := got["2026-03-03"]
	if multi.Hours != "2.5h" {
		t.Errorf("multi-entry total = %q, want 2.5h", multi.Hours)
	}
	if multi.WorklogID != "" || multi.Comment != "" {
		t.Errorf("multi-entry day must not be editable in place: %+v", multi)
	}
}

func TestJiraRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/ok":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"x"}`))
		case "/echo":
			var in map[string]string
			_ = json.NewDecoder(r.Body).Decode(&in)
			if r.Header.Get("Content-Type") != "application/json" || in["a"] != "b" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusCreated)
		case "/badjson":
			_, _ = w.Write([]byte(`not json`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	var out struct{ Name string }
	if err := jiraGet(srv.URL, "tok", "/ok", &out); err != nil || out.Name != "x" {
		t.Errorf("jiraGet: err=%v out=%+v", err, out)
	}
	if err := jiraPost(srv.URL, "tok", "/echo", map[string]string{"a": "b"}); err != nil {
		t.Errorf("jiraPost: %v", err)
	}
	if err := jiraGet(srv.URL, "bad", "/ok", &out); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("wrong token should report status 401, got %v", err)
	}
	if err := jiraGet(srv.URL, "tok", "/missing", &out); err == nil {
		t.Error("404 should be an error")
	}
	if err := jiraGet(srv.URL, "tok", "/badjson", &out); err == nil {
		t.Error("malformed JSON should be an error")
	}
}

func TestJiraRequestDoesNotLeakTokenInError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	err := jiraGet(srv.URL, "secret-token-value", "/x", nil)
	if err == nil || strings.Contains(err.Error(), "secret-token-value") {
		t.Errorf("error must exist and not contain the token: %v", err)
	}
}

// Command mockjira is a standalone, in-memory simulation of a self-hosted
// Jira Server/Data Center instance's REST API v2 (myself, issue search, and
// issue worklogs), used to test Jira Punch without a real Jira server.
//
// Run it separately from Jira Punch:
//
//	go run ./cmd/mockjira
//
// Then in Jira Punch's login screen, use domain "http://localhost:8089" and
// the token printed on startup (default "mock-token").
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type mockUserInfo struct {
	Key         string
	Name        string
	DisplayName string
	Email       string
}

type mockWorklog struct {
	ID               string
	AuthorKey        string
	AuthorName       string
	Started          time.Time
	TimeSpentSeconds int
	Comment          string
}

type mockIssue struct {
	Key               string
	Summary           string
	Resolved          bool
	OriginalEstimate  string
	RemainingEstimate string
	// RemainingEstimateSeconds mirrors real Jira's timetracking.remainingEstimateSeconds,
	// which is what the timesheet grid uses (the pretty RemainingEstimate string
	// above is only shown read-only in the log-work dialog).
	RemainingEstimateSeconds int
	Worklogs                 []mockWorklog
}

var (
	user          mockUserInfo
	issues        []mockIssue
	expectedToken string
)

func buildDummyData() {
	now := time.Now()

	user = mockUserInfo{
		Key:         "JIRAUSER00001",
		Name:        "demo.user",
		DisplayName: "Demo User",
		Email:       "demo.user@example.com",
	}

	issues = []mockIssue{
		{
			Key:                      "PROJ-101",
			Summary:                  "Fix login redirect bug that sends users to the wrong tenant subdomain after SSO callback",
			Resolved:                 false,
			OriginalEstimate:         "2d",
			RemainingEstimate:        "1d",
			RemainingEstimateSeconds: 1 * 8 * 3600,
			Worklogs: []mockWorklog{
				worklog("w1", now.AddDate(0, 0, -2), 3*3600, "Investigated root cause"),
				worklog("w2", now.AddDate(0, 0, -1), 4*3600+1800, "Implemented fix"),
				worklog("w3", now, 2*3600, "Code review follow-up"),
			},
		},
		{
			Key:                      "PROJ-102",
			Summary:                  "Design new dashboard widgets",
			Resolved:                 false,
			OriginalEstimate:         "3d",
			RemainingEstimate:        "3d",
			RemainingEstimateSeconds: 3 * 8 * 3600,
			Worklogs:                 nil, // assigned, nothing logged yet
		},
		{
			Key:      "PROJ-103",
			Summary:  "Migrate legacy billing service off the deprecated SOAP API and onto the new internal gRPC billing gateway",
			Resolved: true,
			Worklogs: []mockWorklog{
				worklog("w4", now.AddDate(0, 0, -3), 6*3600, "Final migration pass"),
			},
		},
		{
			Key:                      "PROJ-104",
			Summary:                  "Performance tuning for reports module: investigate slow queries, add missing indexes, and cache repeated aggregations",
			Resolved:                 false,
			OriginalEstimate:         "1w",
			RemainingEstimate:        "3d",
			RemainingEstimateSeconds: 3 * 8 * 3600,
			// filled in below with enough entries to force pagination
		},
		{
			Key:      "PROJ-105",
			Summary:  "Archive old marketing site and redirect all legacy URLs to the new corporate site with proper 301s",
			Resolved: true,
			Worklogs: nil, // closed, nothing logged, only visible with includeClosed
		},
	}

	// PROJ-104 gets 25 worklogs (one per day) so the search response's
	// embedded page (capped at 20, like real Jira) forces Jira Punch to fall
	// back to paginated /issue/{key}/worklog requests.
	for i := 0; i < 25; i++ {
		issues[3].Worklogs = append(issues[3].Worklogs, worklog(
			fmt.Sprintf("w104-%d", i),
			now.AddDate(0, 0, -i),
			3600,
			fmt.Sprintf("Perf tuning session %d", i+1),
		))
	}
}

func worklog(id string, started time.Time, seconds int, comment string) mockWorklog {
	return mockWorklog{
		ID:               id,
		AuthorKey:        user.Key,
		AuthorName:       user.Name,
		Started:          started,
		TimeSpentSeconds: seconds,
		Comment:          comment,
	}
}

func main() {
	port := flag.String("port", "8089", "port to listen on")
	token := flag.String("token", "mock-token", "bearer token clients must send")
	flag.Parse()
	expectedToken = *token

	buildDummyData()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /rest/api/2/myself", handleMyself)
	mux.HandleFunc("GET /rest/api/2/search", handleSearch)
	mux.HandleFunc("GET /rest/api/2/issue/{key}", handleGetIssue)
	mux.HandleFunc("PUT /rest/api/2/issue/{key}", handleUpdateIssue)
	mux.HandleFunc("GET /rest/api/2/issue/{key}/worklog", handleIssueWorklog)
	mux.HandleFunc("POST /rest/api/2/issue/{key}/worklog", handleCreateWorklog)
	mux.HandleFunc("PUT /rest/api/2/issue/{key}/worklog/{worklogId}", handleUpdateWorklog)

	addr := ":" + *port
	log.Printf("Mock Jira server listening on http://localhost%s", addr)
	log.Printf("Jira Punch login: domain=\"http://localhost%s\" token=%q", addr, expectedToken)
	log.Fatal(http.ListenAndServe(addr, logRequests(mux)))
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.String())
		next.ServeHTTP(w, r)
	})
}

func checkAuth(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("Authorization") == "Bearer "+expectedToken {
		return true
	}
	log.Printf("rejected %s %s: missing or wrong bearer token", r.Method, r.URL.Path)
	writeJSON(w, http.StatusUnauthorized, map[string]any{
		"errorMessages": []string{"Login required"},
	})
	return false
}

func handleMyself(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(w, r) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"key":          user.Key,
		"name":         user.Name,
		"displayName":  user.DisplayName,
		"emailAddress": user.Email,
		"avatarUrls": map[string]string{
			"48x48": "https://www.gravatar.com/avatar/0?d=mp&f=y&s=48",
			"32x32": "https://www.gravatar.com/avatar/0?d=mp&f=y&s=32",
			"24x24": "https://www.gravatar.com/avatar/0?d=mp&f=y&s=24",
			"16x16": "https://www.gravatar.com/avatar/0?d=mp&f=y&s=16",
		},
	})
}

const embeddedWorklogCap = 20

func handleSearch(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(w, r) {
		return
	}

	jql := r.URL.Query().Get("jql")
	startAt := atoiOrDefault(r.URL.Query().Get("startAt"), 0)
	maxResults := atoiOrDefault(r.URL.Query().Get("maxResults"), 50)

	includeClosed := !strings.Contains(jql, "statusCategory != Done")
	start, end, hasDateBounds := extractDateBounds(jql)

	matched := make([]mockIssue, 0, len(issues))
	for _, issue := range issues {
		assigneeMatch := includeClosed || !issue.Resolved
		worklogMatch := hasDateBounds && issueHasWorklogInRange(issue, start, end)
		if assigneeMatch || worklogMatch {
			matched = append(matched, issue)
		}
	}

	total := len(matched)
	page := paginateIssues(matched, startAt, maxResults)

	type worklogPageJSON struct {
		StartAt    int           `json:"startAt"`
		MaxResults int           `json:"maxResults"`
		Total      int           `json:"total"`
		Worklogs   []worklogJSON `json:"worklogs"`
	}
	type statusCategoryJSON struct {
		Key string `json:"key"`
	}
	type statusJSON struct {
		Name           string             `json:"name"`
		StatusCategory statusCategoryJSON `json:"statusCategory"`
	}
	type issueJSON struct {
		Key    string `json:"key"`
		Fields struct {
			Summary      string          `json:"summary"`
			Status       statusJSON      `json:"status"`
			Worklog      worklogPageJSON `json:"worklog"`
			TimeTracking struct {
				RemainingEstimateSeconds int `json:"remainingEstimateSeconds"`
			} `json:"timetracking"`
		} `json:"fields"`
	}

	respIssues := make([]issueJSON, 0, len(page))
	for _, issue := range page {
		var ij issueJSON
		ij.Key = issue.Key
		ij.Fields.Summary = issue.Summary
		if issue.Resolved {
			ij.Fields.Status = statusJSON{Name: "Closed", StatusCategory: statusCategoryJSON{Key: "done"}}
		} else {
			ij.Fields.Status = statusJSON{Name: "In Progress", StatusCategory: statusCategoryJSON{Key: "indeterminate"}}
		}
		ij.Fields.TimeTracking.RemainingEstimateSeconds = issue.RemainingEstimateSeconds

		embedded := issue.Worklogs
		if len(embedded) > embeddedWorklogCap {
			embedded = embedded[:embeddedWorklogCap]
		}
		ij.Fields.Worklog = worklogPageJSON{
			StartAt:    0,
			MaxResults: embeddedWorklogCap,
			Total:      len(issue.Worklogs),
			Worklogs:   toWorklogJSON(embedded),
		}
		respIssues = append(respIssues, ij)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"startAt":    startAt,
		"maxResults": maxResults,
		"total":      total,
		"issues":     respIssues,
	})
}

func handleIssueWorklog(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(w, r) {
		return
	}

	key := r.PathValue("key")
	issue := findIssue(key)
	if issue == nil {
		http.NotFound(w, r)
		return
	}

	startAt := atoiOrDefault(r.URL.Query().Get("startAt"), 0)
	maxResults := atoiOrDefault(r.URL.Query().Get("maxResults"), 100)

	total := len(issue.Worklogs)
	page := paginateWorklogs(issue.Worklogs, startAt, maxResults)

	writeJSON(w, http.StatusOK, map[string]any{
		"startAt":    startAt,
		"maxResults": maxResults,
		"total":      total,
		"worklogs":   toWorklogJSON(page),
	})
}

func handleGetIssue(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(w, r) {
		return
	}
	issue := findIssue(r.PathValue("key"))
	if issue == nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"key": issue.Key,
		"fields": map[string]any{
			"summary": issue.Summary,
			"timetracking": map[string]any{
				"originalEstimate":  issue.OriginalEstimate,
				"remainingEstimate": issue.RemainingEstimate,
			},
		},
	})
}

func handleUpdateIssue(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(w, r) {
		return
	}
	issue := findIssue(r.PathValue("key"))
	if issue == nil {
		http.NotFound(w, r)
		return
	}

	var body struct {
		Fields struct {
			TimeTracking struct {
				OriginalEstimate string `json:"originalEstimate"`
			} `json:"timetracking"`
		} `json:"fields"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errorMessages": []string{"invalid request body"}})
		return
	}

	if body.Fields.TimeTracking.OriginalEstimate != "" {
		issue.OriginalEstimate = body.Fields.TimeTracking.OriginalEstimate
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleCreateWorklog(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(w, r) {
		return
	}
	issue := findIssue(r.PathValue("key"))
	if issue == nil {
		http.NotFound(w, r)
		return
	}

	var body struct {
		Started   string `json:"started"`
		TimeSpent string `json:"timeSpent"`
		Comment   string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errorMessages": []string{"invalid request body"}})
		return
	}

	started, err := time.Parse("2006-01-02T15:04:05.000-0700", body.Started)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errorMessages": []string{"invalid started date"}})
		return
	}

	seconds := parseDurationSeconds(body.TimeSpent)
	if seconds <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errorMessages": []string{"invalid timeSpent"}})
		return
	}

	entry := mockWorklog{
		ID:               fmt.Sprintf("new-%d", time.Now().UnixNano()),
		AuthorKey:        user.Key,
		AuthorName:       user.Name,
		Started:          started,
		TimeSpentSeconds: seconds,
		Comment:          body.Comment,
	}
	issue.Worklogs = append(issue.Worklogs, entry)

	switch r.URL.Query().Get("adjustEstimate") {
	case "new":
		issue.RemainingEstimate = r.URL.Query().Get("newEstimate")
	case "auto":
		issue.RemainingEstimate = reduceEstimate(issue.RemainingEstimate, seconds)
	}

	writeJSON(w, http.StatusCreated, toWorklogJSON([]mockWorklog{entry})[0])
}

func handleUpdateWorklog(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(w, r) {
		return
	}
	issue := findIssue(r.PathValue("key"))
	if issue == nil {
		http.NotFound(w, r)
		return
	}

	worklogID := r.PathValue("worklogId")
	var target *mockWorklog
	for i := range issue.Worklogs {
		if issue.Worklogs[i].ID == worklogID {
			target = &issue.Worklogs[i]
			break
		}
	}
	if target == nil {
		http.NotFound(w, r)
		return
	}

	var body struct {
		Started   string `json:"started"`
		TimeSpent string `json:"timeSpent"`
		Comment   string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errorMessages": []string{"invalid request body"}})
		return
	}

	started, err := time.Parse("2006-01-02T15:04:05.000-0700", body.Started)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errorMessages": []string{"invalid started date"}})
		return
	}

	seconds := parseDurationSeconds(body.TimeSpent)
	if seconds <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errorMessages": []string{"invalid timeSpent"}})
		return
	}

	target.Started = started
	target.TimeSpentSeconds = seconds
	target.Comment = body.Comment

	if newEstimate := r.URL.Query().Get("newEstimate"); r.URL.Query().Get("adjustEstimate") == "new" {
		issue.RemainingEstimate = newEstimate
	}

	writeJSON(w, http.StatusOK, toWorklogJSON([]mockWorklog{*target})[0])
}

var durationTokenRe = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*(w|d|h|m)`)

// parseDurationSeconds parses a Jira-style duration string (e.g. "1d 4h",
// "2h 30m") into seconds, assuming 8 hours/day and 5 days/week.
func parseDurationSeconds(s string) int {
	const hoursPerDay = 8
	const daysPerWeek = 5
	var total float64
	for _, m := range durationTokenRe.FindAllStringSubmatch(s, -1) {
		value, _ := strconv.ParseFloat(m[1], 64)
		switch strings.ToLower(m[2]) {
		case "w":
			total += value * daysPerWeek * hoursPerDay * 3600
		case "d":
			total += value * hoursPerDay * 3600
		case "h":
			total += value * 3600
		case "m":
			total += value * 60
		}
	}
	return int(total)
}

func formatDurationSeconds(seconds int) string {
	if seconds <= 0 {
		return "0h"
	}
	const hoursPerDay = 8
	hours := seconds / 3600
	days := hours / hoursPerDay
	remHours := hours % hoursPerDay
	var parts []string
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%dd", days))
	}
	if remHours > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%dh", remHours))
	}
	return strings.Join(parts, " ")
}

func reduceEstimate(current string, reduceBySeconds int) string {
	remaining := parseDurationSeconds(current) - reduceBySeconds
	if remaining < 0 {
		remaining = 0
	}
	return formatDurationSeconds(remaining)
}

type worklogJSON struct {
	ID     string `json:"id"`
	Author struct {
		Key         string `json:"key"`
		Name        string `json:"name"`
		DisplayName string `json:"displayName"`
	} `json:"author"`
	Started          string `json:"started"`
	TimeSpentSeconds int    `json:"timeSpentSeconds"`
	TimeSpent        string `json:"timeSpent"`
	Comment          string `json:"comment"`
}

func toWorklogJSON(entries []mockWorklog) []worklogJSON {
	out := make([]worklogJSON, 0, len(entries))
	for _, e := range entries {
		var wj worklogJSON
		wj.ID = e.ID
		wj.Author.Key = e.AuthorKey
		wj.Author.Name = e.AuthorName
		wj.Author.DisplayName = user.DisplayName
		wj.Started = e.Started.Format("2006-01-02T15:04:05.000-0700")
		wj.TimeSpentSeconds = e.TimeSpentSeconds
		wj.TimeSpent = fmt.Sprintf("%.1fh", float64(e.TimeSpentSeconds)/3600)
		wj.Comment = e.Comment
		out = append(out, wj)
	}
	return out
}

func findIssue(key string) *mockIssue {
	for i := range issues {
		if issues[i].Key == key {
			return &issues[i]
		}
	}
	return nil
}

var dateBoundsRe = regexp.MustCompile(`worklogDate >= "([\d-]+)" AND worklogDate <= "([\d-]+)"`)

func extractDateBounds(jql string) (start, end time.Time, ok bool) {
	m := dateBoundsRe.FindStringSubmatch(jql)
	if m == nil {
		return time.Time{}, time.Time{}, false
	}
	start, err1 := time.ParseInLocation("2006-01-02", m[1], time.Local)
	end, err2 := time.ParseInLocation("2006-01-02", m[2], time.Local)
	if err1 != nil || err2 != nil {
		return time.Time{}, time.Time{}, false
	}
	end = end.Add(24*time.Hour - time.Second)
	return start, end, true
}

func issueHasWorklogInRange(issue mockIssue, start, end time.Time) bool {
	for _, wl := range issue.Worklogs {
		if wl.AuthorKey != user.Key {
			continue
		}
		if wl.Started.Before(start) || wl.Started.After(end) {
			continue
		}
		return true
	}
	return false
}

func paginateIssues(items []mockIssue, startAt, maxResults int) []mockIssue {
	if startAt > len(items) {
		startAt = len(items)
	}
	end := startAt + maxResults
	if end > len(items) {
		end = len(items)
	}
	return items[startAt:end]
}

func paginateWorklogs(items []mockWorklog, startAt, maxResults int) []mockWorklog {
	if startAt > len(items) {
		startAt = len(items)
	}
	end := startAt + maxResults
	if end > len(items) {
		end = len(items)
	}
	return items[startAt:end]
}

func atoiOrDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

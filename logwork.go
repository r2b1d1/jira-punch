package main

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// IssueDetails holds the read-only context shown in the log-work dialog.
type IssueDetails struct {
	Summary           string `json:"summary"`
	OriginalEstimate  string `json:"originalEstimate"`
	RemainingEstimate string `json:"remainingEstimate"`
}

// GetIssueDetails fetches the issue summary and current time-tracking
// estimates, used to prefill the log-work dialog.
func (a *App) GetIssueDetails(issueKey string) (*IssueDetails, error) {
	if a.jiraDomain == "" || a.jiraToken == "" {
		return nil, fmt.Errorf("not signed in")
	}

	var resp struct {
		Fields struct {
			Summary      string `json:"summary"`
			TimeTracking struct {
				OriginalEstimate  string `json:"originalEstimate"`
				RemainingEstimate string `json:"remainingEstimate"`
			} `json:"timetracking"`
		} `json:"fields"`
	}

	path := fmt.Sprintf("/rest/api/2/issue/%s?fields=summary,timetracking", url.PathEscape(issueKey))
	if err := jiraGet(a.jiraDomain, a.jiraToken, path, &resp); err != nil {
		return nil, err
	}

	return &IssueDetails{
		Summary:           resp.Fields.Summary,
		OriginalEstimate:  resp.Fields.TimeTracking.OriginalEstimate,
		RemainingEstimate: resp.Fields.TimeTracking.RemainingEstimate,
	}, nil
}

// LogWorkInput is the data submitted from the log-work dialog. When
// WorklogID is set, the existing worklog entry is updated in place rather
// than a new one being created (which would add to the day's total instead
// of replacing it). Original/remaining estimate are read-only context in
// the dialog and are not submitted.
type LogWorkInput struct {
	IssueKey  string `json:"issueKey"`
	WorklogID string `json:"worklogId"`
	Date      string `json:"date"` // "YYYY-MM-DD"
	TimeSpent string `json:"timeSpent"`
	Comment   string `json:"comment"`
}

// LogWork creates or updates a worklog entry on the given issue. Jira's
// default "auto" behavior reduces the remaining estimate by the logged time.
func (a *App) LogWork(input LogWorkInput) error {
	if a.jiraDomain == "" || a.jiraToken == "" {
		return fmt.Errorf("not signed in")
	}
	if strings.TrimSpace(input.IssueKey) == "" {
		return fmt.Errorf("issue key is required")
	}
	if strings.TrimSpace(input.TimeSpent) == "" {
		return fmt.Errorf("worked time is required")
	}

	input.TimeSpent = normalizeDuration(input.TimeSpent)

	date, err := time.ParseInLocation("2006-01-02", input.Date, time.Local)
	if err != nil {
		return fmt.Errorf("invalid date")
	}
	started := time.Date(date.Year(), date.Month(), date.Day(), 9, 0, 0, 0, time.Local).
		Format("2006-01-02T15:04:05.000-0700")

	issuePath := fmt.Sprintf("/rest/api/2/issue/%s", url.PathEscape(input.IssueKey))

	params := url.Values{}
	params.Set("adjustEstimate", "auto")

	worklogBody := map[string]any{
		"started":   started,
		"timeSpent": input.TimeSpent,
	}
	if strings.TrimSpace(input.Comment) != "" {
		worklogBody["comment"] = input.Comment
	}

	if strings.TrimSpace(input.WorklogID) != "" {
		worklogPath := fmt.Sprintf("%s/worklog/%s?%s", issuePath, url.PathEscape(input.WorklogID), params.Encode())
		if err := jiraPut(a.jiraDomain, a.jiraToken, worklogPath, worklogBody); err != nil {
			return fmt.Errorf("failed to update logged work: %w", err)
		}
		return nil
	}

	worklogPath := fmt.Sprintf("%s/worklog?%s", issuePath, params.Encode())
	if err := jiraPost(a.jiraDomain, a.jiraToken, worklogPath, worklogBody); err != nil {
		return fmt.Errorf("failed to log work: %w", err)
	}

	return nil
}

var durationTokenRe = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(semaines?|sem\.?|jours?|j\.?|heures?|h\.?|minutes?|min\.?|m\.?|w|d)`)

// normalizeDuration rewrites common French duration shorthand (e.g. "2j",
// "1 sem", "3 heures") into the English w/d/h/m letters Jira's duration
// grammar actually requires, regardless of the instance's display language.
// Tokens that don't match any known unit are left untouched, so Jira's own
// validation still applies to anything this doesn't recognize.
func normalizeDuration(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return trimmed
	}

	matches := durationTokenRe.FindAllStringSubmatch(trimmed, -1)
	if len(matches) == 0 {
		return trimmed
	}

	parts := make([]string, 0, len(matches))
	for _, m := range matches {
		value := strings.Replace(m[1], ",", ".", 1)
		unit := strings.ToLower(m[2])

		var code string
		switch {
		case strings.HasPrefix(unit, "sem") || unit == "w":
			code = "w"
		case strings.HasPrefix(unit, "j") || unit == "d":
			code = "d"
		case strings.HasPrefix(unit, "h"):
			code = "h"
		case strings.HasPrefix(unit, "min") || unit == "m":
			code = "m"
		default:
			continue
		}
		parts = append(parts, value+code)
	}

	if len(parts) == 0 {
		return trimmed
	}
	return strings.Join(parts, " ")
}

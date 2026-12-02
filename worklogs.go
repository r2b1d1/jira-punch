package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// TimesheetRow is one issue's worklogs for the requesting user, grouped by
// day, matching the shape the frontend grid expects.
type TimesheetRow struct {
	IssueKey                 string                 `json:"issueKey"`
	Summary                  string                 `json:"summary"`
	Resolved                 bool                   `json:"resolved"`
	RemainingEstimateSeconds int                    `json:"remainingEstimateSeconds"`
	Logs                     map[string]WorklogCell `json:"logs"`
}

// WorklogCell is the logged time for one issue on one day. WorklogID and
// Comment are only populated when exactly one worklog entry exists for that
// day, which is what allows the log-work dialog to edit it in place instead
// of creating an additional entry that would add to the total.
type WorklogCell struct {
	Hours     string `json:"hours"`
	WorklogID string `json:"worklogId,omitempty"`
	Comment   string `json:"comment,omitempty"`
}

type jiraWorklogAuthor struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

type jiraWorklogEntry struct {
	ID               string            `json:"id"`
	Author           jiraWorklogAuthor `json:"author"`
	Started          string            `json:"started"`
	TimeSpentSeconds int               `json:"timeSpentSeconds"`
	Comment          string            `json:"comment"`
}

type jiraWorklogPage struct {
	StartAt    int                `json:"startAt"`
	MaxResults int                `json:"maxResults"`
	Total      int                `json:"total"`
	Worklogs   []jiraWorklogEntry `json:"worklogs"`
}

type jiraSearchResponse struct {
	StartAt    int `json:"startAt"`
	MaxResults int `json:"maxResults"`
	Total      int `json:"total"`
	Issues     []struct {
		Key    string `json:"key"`
		Fields struct {
			Summary      string          `json:"summary"`
			Status       jiraStatus      `json:"status"`
			Worklog      jiraWorklogPage `json:"worklog"`
			TimeTracking struct {
				RemainingEstimateSeconds int `json:"remainingEstimateSeconds"`
			} `json:"timetracking"`
		} `json:"fields"`
	} `json:"issues"`
}

type jiraStatus struct {
	StatusCategory struct {
		Key string `json:"key"`
	} `json:"statusCategory"`
}

// FetchTimesheet returns one row per issue the signed-in user tracks: every
// issue currently assigned to them (optionally including closed/resolved
// ones), plus any issue (regardless of assignee) they logged time on between
// startDate and endDate (inclusive, "YYYY-MM-DD"). Rows are included even
// when they have no worklog in the period, so the grid can show them with
// empty cells to fill in.
func (a *App) FetchTimesheet(startDate, endDate string, includeClosed bool) ([]TimesheetRow, error) {
	if a.jiraDomain == "" || a.jiraToken == "" || a.jiraUser == nil {
		return nil, fmt.Errorf("not signed in")
	}

	start, end, err := parseDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	// statusCategory is used instead of "resolution = Unresolved" because many
	// custom workflows never populate the Resolution field on transition,
	// which would make that clause match everything regardless of status.
	// Every status, including custom ones, maps to one of exactly three
	// built-in categories (new, indeterminate, done), so this is reliable
	// across any workflow configuration.
	assigneeClause := "assignee = currentUser()"
	if !includeClosed {
		assigneeClause += " AND statusCategory != Done"
	}

	jql := fmt.Sprintf(
		`(%s) OR (worklogAuthor = currentUser() AND worklogDate >= "%s" AND worklogDate <= "%s")`,
		assigneeClause, startDate, endDate,
	)

	rows := make([]TimesheetRow, 0)
	startAt := 0
	const issuePageSize = 50

	for {
		var page jiraSearchResponse
		params := url.Values{}
		params.Set("jql", jql)
		params.Set("fields", "summary,worklog,status,timetracking")
		params.Set("startAt", strconv.Itoa(startAt))
		params.Set("maxResults", strconv.Itoa(issuePageSize))

		if err := jiraGet(a.jiraDomain, a.jiraToken, "/rest/api/2/search?"+params.Encode(), &page); err != nil {
			return nil, err
		}

		for _, issue := range page.Issues {
			entries := issue.Fields.Worklog.Worklogs

			// The search response caps worklogs per issue (maxResults); fetch
			// the rest directly from the issue if there are more.
			if issue.Fields.Worklog.Total > len(entries) {
				more, err := fetchRemainingWorklogs(a.jiraDomain, a.jiraToken, issue.Key, len(entries))
				if err != nil {
					return nil, err
				}
				entries = append(entries, more...)
			}

			logs := aggregateWorklogs(entries, a.jiraUser.Key, start, end)

			rows = append(rows, TimesheetRow{
				IssueKey:                 issue.Key,
				Summary:                  issue.Fields.Summary,
				Resolved:                 issue.Fields.Status.StatusCategory.Key == "done",
				RemainingEstimateSeconds: issue.Fields.TimeTracking.RemainingEstimateSeconds,
				Logs:                     logs,
			})
		}

		startAt += len(page.Issues)
		if startAt >= page.Total || len(page.Issues) == 0 {
			break
		}
	}

	return rows, nil
}

func fetchRemainingWorklogs(domain, token, issueKey string, alreadyFetched int) ([]jiraWorklogEntry, error) {
	var entries []jiraWorklogEntry
	startAt := alreadyFetched
	const pageSize = 100

	for {
		var page jiraWorklogPage
		params := url.Values{}
		params.Set("startAt", strconv.Itoa(startAt))
		params.Set("maxResults", strconv.Itoa(pageSize))

		path := fmt.Sprintf("/rest/api/2/issue/%s/worklog?%s", url.PathEscape(issueKey), params.Encode())
		if err := jiraGet(domain, token, path, &page); err != nil {
			return nil, err
		}

		entries = append(entries, page.Worklogs...)
		startAt += len(page.Worklogs)
		if startAt >= page.Total || len(page.Worklogs) == 0 {
			break
		}
	}

	return entries, nil
}

func aggregateWorklogs(entries []jiraWorklogEntry, userKey string, start, end time.Time) map[string]WorklogCell {
	entriesByDate := map[string][]jiraWorklogEntry{}

	for _, entry := range entries {
		if entry.Author.Key != userKey && entry.Author.Name != userKey {
			continue
		}

		started, err := time.Parse("2006-01-02T15:04:05.000-0700", entry.Started)
		if err != nil {
			continue
		}
		if started.Before(start) || started.After(end) {
			continue
		}

		dateKey := started.Format("2006-01-02")
		entriesByDate[dateKey] = append(entriesByDate[dateKey], entry)
	}

	logs := make(map[string]WorklogCell, len(entriesByDate))
	for date, dayEntries := range entriesByDate {
		var seconds int
		for _, e := range dayEntries {
			seconds += e.TimeSpentSeconds
		}

		cell := WorklogCell{Hours: formatHours(float64(seconds) / 3600)}
		// Only offer in-place editing when the day's total comes from a
		// single worklog entry; with several entries it's ambiguous which
		// one "editing this cell" should mean, so fall back to creating a
		// new entry on save in that case.
		if len(dayEntries) == 1 {
			cell.WorklogID = dayEntries[0].ID
			cell.Comment = dayEntries[0].Comment
		}
		logs[date] = cell
	}
	return logs
}

func formatHours(hours float64) string {
	return strconv.FormatFloat(hours, 'f', -1, 64) + "h"
}

func parseDateRange(startDate, endDate string) (time.Time, time.Time, error) {
	start, err := time.ParseInLocation("2006-01-02", startDate, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid start date")
	}
	end, err := time.ParseInLocation("2006-01-02", endDate, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid end date")
	}
	end = end.Add(24*time.Hour - time.Second)
	return start, end, nil
}

// jiraGet performs an authenticated GET against the Jira REST API and
// decodes the JSON response into out.
func jiraGet(domain, token, path string, out interface{}) error {
	return jiraRequest(http.MethodGet, domain, token, path, nil, out)
}

// jiraPost performs an authenticated POST with a JSON body. The response
// body is discarded (pass a non-nil out via jiraRequest directly if needed).
func jiraPost(domain, token, path string, body interface{}) error {
	return jiraRequest(http.MethodPost, domain, token, path, body, nil)
}

// jiraPut performs an authenticated PUT with a JSON body.
func jiraPut(domain, token, path string, body interface{}) error {
	return jiraRequest(http.MethodPut, domain, token, path, body, nil)
}

// jiraRequest performs an authenticated Jira REST API call, optionally
// sending a JSON body and/or decoding a JSON response into out.
func jiraRequest(method, domain, token, path string, body, out interface{}) error {
	var reqBodyBytes []byte
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to encode request: %w", err)
		}
		reqBodyBytes = data
		reqBody = bytes.NewReader(data)
	}

	fullURL := jiraBaseURL(domain) + path

	req, err := http.NewRequest(method, fullURL, reqBody)
	if err != nil {
		return fmt.Errorf("invalid request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("unable to reach Jira: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("unable to read Jira response")
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("Jira %s %s failed: status=%d reqBody=%s respBody=%s", method, path, resp.StatusCode, truncateForLog(reqBodyBytes), truncateForLog(respBody))
		return fmt.Errorf("Jira request failed (status %d), check the logs", resp.StatusCode)
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			log.Printf("Jira %s %s: unmarshal error: %v body=%s", method, path, err, truncateForLog(respBody))
			return fmt.Errorf("unexpected response from Jira")
		}
	}

	return nil
}

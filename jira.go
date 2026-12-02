package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type JiraUser struct {
	Key          string `json:"key"`
	DisplayName  string `json:"displayName"`
	EmailAddress string `json:"emailAddress"`
	AvatarURL    string `json:"avatarUrl"`
}

// jiraUserResponse mirrors the raw Jira Server/Data Center "myself" payload
// (API v2): key, name, nested avatarUrls per size.
type jiraUserResponse struct {
	Key          string            `json:"key"`
	Name         string            `json:"name"`
	DisplayName  string            `json:"displayName"`
	EmailAddress string            `json:"emailAddress"`
	AvatarURLs   map[string]string `json:"avatarUrls"`
}

// VerifyJiraCredentials checks the given Jira personal access token against
// the Jira REST API. On success the token is kept in memory for the
// lifetime of this session only — it is never written to disk, so the user
// must re-enter it every time the app is launched or after signing out.
func (a *App) VerifyJiraCredentials(domain, token string) (*JiraUser, error) {
	domain = normalizeJiraDomain(domain)
	token = strings.TrimSpace(token)

	if domain == "" || token == "" {
		return nil, fmt.Errorf("domain and token are required")
	}
	if err := validateJiraDomain(domain); err != nil {
		return nil, err
	}

	user, err := fetchJiraUser(domain, token)
	if err != nil {
		return nil, err
	}

	a.jiraDomain = domain
	a.jiraToken = token
	a.jiraUser = user

	return user, nil
}

// OpenIssueInBrowser opens the given issue's Jira page in the user's
// default system browser.
func (a *App) OpenIssueInBrowser(issueKey string) error {
	if a.jiraDomain == "" {
		return fmt.Errorf("not signed in")
	}
	issueURL := jiraBaseURL(a.jiraDomain) + "/browse/" + url.PathEscape(issueKey)
	wailsruntime.BrowserOpenURL(a.ctx, issueURL)
	return nil
}

// Logout clears the in-memory Jira session. The user must re-enter their
// token to sign in again.
func (a *App) Logout() {
	a.jiraDomain = ""
	a.jiraToken = ""
	a.jiraUser = nil
}

func normalizeJiraDomain(domain string) string {
	domain = strings.TrimSpace(domain)
	return strings.TrimSuffix(domain, "/")
}

// jiraBaseURL resolves a domain to a full base URL. A domain with an
// explicit scheme (e.g. "http://localhost:8089", used for the local mock
// Jira server) is used as-is; otherwise https is assumed.
func jiraBaseURL(domain string) string {
	if strings.HasPrefix(domain, "http://") || strings.HasPrefix(domain, "https://") {
		return domain
	}
	return "https://" + domain
}

// validateJiraDomain refuses anything that would send the token in clear
// text or to an unexpected scheme: https is the default, and plain http is
// only accepted for loopback hosts (the local mock Jira server).
func validateJiraDomain(domain string) error {
	if !strings.Contains(domain, "://") {
		domain = "https://" + domain
	}
	u, err := url.Parse(domain)
	if err != nil || u.Hostname() == "" {
		return fmt.Errorf("invalid Jira domain")
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		host := strings.ToLower(u.Hostname())
		if host == "localhost" || strings.HasSuffix(host, ".localhost") || host == "127.0.0.1" || host == "::1" {
			return nil
		}
		return fmt.Errorf("plain http is only allowed for localhost; use https so your token is encrypted")
	default:
		return fmt.Errorf("unsupported scheme %q; use https", u.Scheme)
	}
}

func fetchJiraUser(domain, token string) (*JiraUser, error) {
	url := jiraBaseURL(domain) + "/rest/api/2/myself"

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Printf("Jira GET %s: invalid request: %v", url, err)
		return nil, fmt.Errorf("invalid Jira domain")
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Jira GET %s: unable to reach Jira: %v", url, err)
		return nil, fmt.Errorf("unable to reach Jira at %s", domain)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Jira GET %s: unable to read response: %v", url, err)
		return nil, fmt.Errorf("unable to read Jira response")
	}

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		log.Printf("Jira GET %s failed: status=%d body=%s", url, resp.StatusCode, truncateForLog(body))
		return nil, fmt.Errorf("invalid token")
	}
	if resp.StatusCode != http.StatusOK {
		log.Printf("Jira GET %s failed: status=%d body=%s", url, resp.StatusCode, truncateForLog(body))
		return nil, fmt.Errorf("Jira responded with status %d", resp.StatusCode)
	}

	if contentType := resp.Header.Get("Content-Type"); !strings.Contains(contentType, "json") {
		log.Printf("Jira GET %s: non-JSON content-type %q, body=%s", url, contentType, truncateForLog(body))
		return nil, fmt.Errorf("failed to sign in to Jira, check the logs")
	}

	var raw jiraUserResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		log.Printf("Jira GET %s: unmarshal error: %v body=%s", url, err, truncateForLog(body))
		return nil, fmt.Errorf("unexpected response from Jira")
	}

	if raw.DisplayName == "" && raw.EmailAddress == "" {
		log.Printf("Jira GET %s: displayName and emailAddress both empty, rejecting body=%s", url, truncateForLog(body))
		return nil, fmt.Errorf("unexpected response from Jira")
	}

	key := raw.Key
	if key == "" {
		key = raw.Name
	}

	avatarURL := raw.AvatarURLs["48x48"]
	if avatarURL == "" {
		for _, candidate := range raw.AvatarURLs {
			avatarURL = candidate
			break
		}
	}

	return &JiraUser{
		Key:          key,
		DisplayName:  raw.DisplayName,
		EmailAddress: raw.EmailAddress,
		AvatarURL:    avatarURL,
	}, nil
}

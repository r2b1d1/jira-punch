package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeJiraDomain(t *testing.T) {
	tests := map[string]string{
		"jira.example.com":         "jira.example.com",
		"  jira.example.com/ ":     "jira.example.com",
		"http://localhost:8089/":   "http://localhost:8089",
		"https://jira.example.com": "https://jira.example.com",
		"":                         "",
		"   ":                      "",
	}
	for in, want := range tests {
		if got := normalizeJiraDomain(in); got != want {
			t.Errorf("normalizeJiraDomain(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestJiraBaseURL(t *testing.T) {
	tests := map[string]string{
		"jira.example.com":         "https://jira.example.com",
		"http://localhost:8089":    "http://localhost:8089",
		"https://jira.example.com": "https://jira.example.com",
	}
	for in, want := range tests {
		if got := jiraBaseURL(in); got != want {
			t.Errorf("jiraBaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFetchJiraUser(t *testing.T) {
	const token = "good-token"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/2/myself" {
			http.NotFound(w, r)
			return
		}
		switch r.Header.Get("Authorization") {
		case "Bearer " + token:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"key":"jdoe","displayName":"Jane Doe","emailAddress":"jane@example.com","avatarUrls":{"48x48":"http://x/a.png"}}`))
		case "Bearer html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>login</html>"))
		case "Bearer empty":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{}`))
		case "Bearer boom":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer srv.Close()

	user, err := fetchJiraUser(srv.URL, token)
	if err != nil {
		t.Fatalf("valid token: unexpected error %v", err)
	}
	if user.DisplayName != "Jane Doe" || user.Key != "jdoe" {
		t.Errorf("unexpected user %+v", user)
	}

	cases := []struct {
		token   string
		wantErr string
	}{
		{"wrong", "invalid token"},
		{"html", "failed to sign in"},
		{"empty", "unexpected response"},
		{"boom", "status 500"},
	}
	for _, c := range cases {
		_, err := fetchJiraUser(srv.URL, c.token)
		if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("token %q: got error %v, want containing %q", c.token, err, c.wantErr)
		}
	}
}

func TestVerifyJiraCredentialsValidatesInput(t *testing.T) {
	a := NewApp()
	if _, err := a.VerifyJiraCredentials("", "tok"); err == nil {
		t.Error("empty domain should be rejected")
	}
	if _, err := a.VerifyJiraCredentials("jira.example.com", "  "); err == nil {
		t.Error("blank token should be rejected")
	}
	if a.jiraToken != "" || a.jiraDomain != "" {
		t.Error("failed sign-in must not store a session")
	}
}

func TestLogoutClearsSession(t *testing.T) {
	a := NewApp()
	a.jiraDomain, a.jiraToken, a.jiraUser = "d", "t", &JiraUser{}
	a.Logout()
	if a.jiraDomain != "" || a.jiraToken != "" || a.jiraUser != nil {
		t.Error("Logout must clear domain, token and user")
	}
}

func TestOpenIssueInBrowserRequiresSignIn(t *testing.T) {
	if err := NewApp().OpenIssueInBrowser("ABC-1"); err == nil {
		t.Error("expected error when not signed in")
	}
}

func TestValidateJiraDomain(t *testing.T) {
	ok := []string{
		"jira.example.com",
		"https://jira.example.com",
		"jira.example.com:8443",
		"http://localhost:8089",
		"http://127.0.0.1:8089",
		"http://[::1]:8089",
		"http://jira.localhost",
	}
	for _, d := range ok {
		if err := validateJiraDomain(d); err != nil {
			t.Errorf("validateJiraDomain(%q) = %v, want nil", d, err)
		}
	}
	bad := []string{
		"http://jira.example.com",
		"http://localhost.evil.com",
		"http://127.0.0.1.evil.com",
		"ftp://jira.example.com",
		"file:///etc/passwd",
		"https://",
		"",
	}
	for _, d := range bad {
		if err := validateJiraDomain(d); err == nil {
			t.Errorf("validateJiraDomain(%q) should be rejected", d)
		}
	}
}

func TestVerifyJiraCredentialsRejectsPlainHTTP(t *testing.T) {
	a := NewApp()
	_, err := a.VerifyJiraCredentials("http://jira.example.com", "tok")
	if err == nil || !strings.Contains(err.Error(), "plain http") {
		t.Errorf("want plain-http error, got %v", err)
	}
	if a.jiraToken != "" {
		t.Error("rejected sign-in must not store the token")
	}
}

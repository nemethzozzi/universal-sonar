package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

// Client talks to the SonarQube REST API using token authentication.
type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// NewClient creates a SonarQube REST client.
func NewClient(baseURL, token string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// CheckStatus verifies server reachability and token validity.
func (c *Client) CheckStatus(ctx context.Context) (string, error) {
	var sys struct {
		Status string `json:"status"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/system/status", nil, &sys); err != nil {
		return "", fmt.Errorf("cannot reach SonarQube at %s: %w", c.BaseURL, err)
	}
	if sys.Status != "UP" {
		return sys.Status, fmt.Errorf("SonarQube status is %q (expected UP)", sys.Status)
	}

	var auth struct {
		Valid bool `json:"valid"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/authentication/validate", nil, &auth); err != nil {
		return sys.Status, fmt.Errorf("token validation failed: %w", err)
	}
	if !auth.Valid {
		return sys.Status, fmt.Errorf("SONAR_TOKEN is invalid or expired")
	}
	return sys.Status, nil
}

// EnsureProject creates the SonarQube project if it does not yet exist.
// If the token lacks project-creation permissions (e.g. a Project Analysis Token), it returns nil with a note.
func (c *Client) EnsureProject(ctx context.Context, key, name string) (created bool, warning string, err error) {
	q := "/api/projects/search?projects=" + url.QueryEscape(key)
	var searchResp struct {
		Components []struct {
			Key string `json:"key"`
		} `json:"components"`
	}
	if err := c.doJSON(ctx, http.MethodGet, q, nil, &searchResp); err != nil {
		return false, fmt.Sprintf("Could not check project existence via API (%v); delegating to sonar-scanner.", err), nil
	}
	if len(searchResp.Components) > 0 {
		return false, "", nil
	}

	form := url.Values{}
	form.Set("project", key)
	form.Set("name", name)
	if err := c.doJSON(ctx, http.MethodPost, "/api/projects/create", strings.NewReader(form.Encode()), nil); err != nil {
		return false, fmt.Sprintf("Could not auto-create project via API (%v); delegating to sonar-scanner.", err), nil
	}
	return true, "", nil
}

// WaitForCETask polls the Compute Engine task until completion or timeout.
func (c *Client) WaitForCETask(ctx context.Context, taskID string) (status string, analysisID string, err error) {
	if taskID == "" {
		return "", "", fmt.Errorf("empty CE task ID")
	}
	deadline := time.Now().Add(2 * time.Minute)
	for {
		var resp struct {
			Task struct {
				Status     string `json:"status"`
				AnalysisID string `json:"analysisId"`
			} `json:"task"`
		}
		if err := c.doJSON(ctx, http.MethodGet, "/api/ce/task?id="+url.QueryEscape(taskID), nil, &resp); err != nil {
			return "", "", err
		}
		switch resp.Task.Status {
		case "SUCCESS", "FAILED", "CANCELED":
			return resp.Task.Status, resp.Task.AnalysisID, nil
		}
		if time.Now().After(deadline) {
			return resp.Task.Status, "", fmt.Errorf("timed out waiting for SonarQube background task %s", taskID)
		}
		select {
		case <-ctx.Done():
			return "", "", ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

// GetQualityGate fetches the Quality Gate status for an analysis ID.
func (c *Client) GetQualityGate(ctx context.Context, analysisID string) (string, error) {
	var resp struct {
		ProjectStatus struct {
			Status string `json:"status"`
		} `json:"projectStatus"`
	}
	path := "/api/qualitygates/project_status?analysisId=" + url.QueryEscape(analysisID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return "", err
	}
	return resp.ProjectStatus.Status, nil
}

// ExportIssues fetches all unresolved issues for projectKey, sorted by severity then file and line.
func (c *Client) ExportIssues(ctx context.Context, projectKey string) ([]model.IssueItem, error) {
	const pageSize = 500
	var out []model.IssueItem
	page := 1

	for {
		path := fmt.Sprintf("/api/issues/search?componentKeys=%s&resolved=false&ps=%d&p=%d",
			url.QueryEscape(projectKey), pageSize, page)
		var resp struct {
			Total  int `json:"total"`
			Issues []struct {
				Key       string `json:"key"`
				Rule      string `json:"rule"`
				Severity  string `json:"severity"`
				Type      string `json:"type"`
				Component string `json:"component"`
				Line      int    `json:"line"`
				Message   string `json:"message"`
				Effort    string `json:"effort"`
			} `json:"issues"`
		}
		if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
			return nil, err
		}
		prefix := projectKey + ":"
		for _, iss := range resp.Issues {
			out = append(out, model.IssueItem{
				Severity: iss.Severity,
				Type:     iss.Type,
				File:     strings.TrimPrefix(iss.Component, prefix),
				Line:     iss.Line,
				Message:  iss.Message,
				Rule:     iss.Rule,
				Effort:   iss.Effort,
				Key:      iss.Key,
			})
		}
		if len(out) >= resp.Total || len(resp.Issues) == 0 {
			break
		}
		page++
	}

	sevOrder := map[string]int{"BLOCKER": 0, "CRITICAL": 1, "MAJOR": 2, "MINOR": 3, "INFO": 4}
	sort.Slice(out, func(i, j int) bool {
		si, ok1 := sevOrder[out[i].Severity]
		if !ok1 {
			si = 5
		}
		sj, ok2 := sevOrder[out[j].Severity]
		if !ok2 {
			sj = 5
		}
		if si != sj {
			return si < sj
		}
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	if c.Token != "" {
		req.SetBasicAuth(c.Token, "")
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d from %s: %s", resp.StatusCode, path, strings.TrimSpace(string(raw)))
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

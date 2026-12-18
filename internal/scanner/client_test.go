package scanner

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientEnsureProjectQualityGateAndIssues(t *testing.T) {
	createdCalled := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _, ok := r.BasicAuth()
		if !ok || user != "tok_123" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/system/status":
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "UP"})
		case "/api/authentication/validate":
			_ = json.NewEncoder(w).Encode(map[string]bool{"valid": true})
		case "/api/projects/search":
			_ = json.NewEncoder(w).Encode(map[string]any{"components": []any{}})
		case "/api/projects/create":
			createdCalled = true
			w.WriteHeader(http.StatusOK)
		case "/api/ce/task":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"task": map[string]string{"status": "SUCCESS", "analysisId": "ana_1"},
			})
		case "/api/qualitygates/project_status":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"projectStatus": map[string]string{"status": "OK"},
			})
		case "/api/issues/search":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"total": 2,
				"issues": []map[string]any{
					{"key": "2", "severity": "MINOR", "type": "CODE_SMELL", "component": "demo:b.ts", "line": 5, "message": "m2", "rule": "r2"},
					{"key": "1", "severity": "CRITICAL", "type": "BUG", "component": "demo:a.ts", "line": 2, "message": "m1", "rule": "r1"},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	c := NewClient(srv.URL, "tok_123")

	if st, err := c.CheckStatus(ctx); err != nil || st != "UP" {
		t.Fatalf("CheckStatus failed: %s %v", st, err)
	}
	created, warn, err := c.EnsureProject(ctx, "demo", "Demo")
	if err != nil || warn != "" || !created || !createdCalled {
		t.Fatalf("EnsureProject unexpected: created=%v warn=%q err=%v", created, warn, err)
	}
	st, anaID, err := c.WaitForCETask(ctx, "task_1")
	if err != nil || st != "SUCCESS" || anaID != "ana_1" {
		t.Fatalf("WaitForCETask unexpected: %s %s %v", st, anaID, err)
	}
	qg, err := c.GetQualityGate(ctx, anaID)
	if err != nil || qg != "OK" {
		t.Fatalf("GetQualityGate unexpected: %s %v", qg, err)
	}
	issues, err := c.ExportIssues(ctx, "demo")
	if err != nil || len(issues) != 2 {
		t.Fatalf("ExportIssues unexpected: %d %v", len(issues), err)
	}
	if issues[0].Severity != "CRITICAL" || issues[0].File != "a.ts" {
		t.Fatalf("expected CRITICAL first with trimmed component prefix, got %+v", issues[0])
	}
}

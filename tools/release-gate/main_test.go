package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testSHA = "0123456789abcdef0123456789abcdef01234567"

func TestRunPassesWhenExactSHAGreen(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/runs"):
			_ = json.NewEncoder(w).Encode(workflowRunsResponse{
				WorkflowRuns: []workflowRun{{
					ID: 101, RunAttempt: 1, Status: "completed", Conclusion: "success", HeadSHA: testSHA, HTMLURL: "https://example.com/run/101",
				}},
			})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/jobs"):
			_ = json.NewEncoder(w).Encode(jobsResponse{
				Jobs: []workflowJob{{Name: "check", Status: "completed", Conclusion: "success"}},
			})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	var log bytes.Buffer
	err := run(context.Background(), srv.Client(), config{
		repo: "mschulkind-oss/goldfish", sha: testSHA, workflow: "ci.yml",
		requiredJobs: []string{"check"}, timeout: 5 * time.Second, pollInterval: time.Millisecond,
		apiBase: srv.URL, token: "tok",
	}, &log)
	if err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}
	if !strings.Contains(log.String(), "verified ci.yml run 101") {
		t.Errorf("unexpected log: %s", log.String())
	}
}

func TestRunNeverRetriesFailedRun(t *testing.T) {
	dispatched := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/dispatches") {
			dispatched = true
		}
		_ = json.NewEncoder(w).Encode(workflowRunsResponse{
			WorkflowRuns: []workflowRun{{
				ID: 202, RunAttempt: 1, Status: "completed", Conclusion: "failure", HeadSHA: testSHA,
			}},
		})
	}))
	defer srv.Close()

	var log bytes.Buffer
	err := run(context.Background(), srv.Client(), config{
		repo: "mschulkind-oss/goldfish", sha: testSHA, workflow: "ci.yml",
		requiredJobs: []string{"check"}, dispatchOnMissing: true,
		timeout: 5 * time.Second, pollInterval: time.Millisecond,
		apiBase: srv.URL, token: "tok",
	}, &log)
	if err == nil || !strings.Contains(err.Error(), `conclusion="failure"`) {
		t.Fatalf("expected failure error, got: %v", err)
	}
	if dispatched {
		t.Fatal("must not dispatch a failed run")
	}
}

func TestRunDispatchesOnMissingThenSucceeds(t *testing.T) {
	calls := 0
	var gotDispatchSHA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/dispatches"):
			var body struct {
				Ref    string            `json:"ref"`
				Inputs map[string]string `json:"inputs"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotDispatchSHA = body.Inputs["sha"]
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/runs"):
			calls++
			if calls == 1 {
				_ = json.NewEncoder(w).Encode(workflowRunsResponse{})
				return
			}
			_ = json.NewEncoder(w).Encode(workflowRunsResponse{
				WorkflowRuns: []workflowRun{{
					ID: 303, RunAttempt: 1, Status: "completed", Conclusion: "success", HeadSHA: testSHA,
				}},
			})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/jobs"):
			_ = json.NewEncoder(w).Encode(jobsResponse{
				Jobs: []workflowJob{{Name: "check", Status: "completed", Conclusion: "success"}},
			})
		}
	}))
	defer srv.Close()

	var log bytes.Buffer
	err := run(context.Background(), srv.Client(), config{
		repo: "mschulkind-oss/goldfish", sha: testSHA, workflow: "ci.yml",
		requiredJobs: []string{"check"}, dispatchOnMissing: true,
		timeout: 5 * time.Second, pollInterval: time.Millisecond,
		apiBase: srv.URL, token: "tok",
	}, &log)
	if err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}
	if gotDispatchSHA != testSHA {
		t.Errorf("dispatched sha = %q, want %q", gotDispatchSHA, testSHA)
	}
}

func TestRunFailsWhenRequiredJobMissing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/runs") {
			_ = json.NewEncoder(w).Encode(workflowRunsResponse{
				WorkflowRuns: []workflowRun{{
					ID: 404, RunAttempt: 1, Status: "completed", Conclusion: "success", HeadSHA: testSHA,
				}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(jobsResponse{Jobs: []workflowJob{{Name: "other", Status: "completed", Conclusion: "success"}}})
	}))
	defer srv.Close()

	var log bytes.Buffer
	err := run(context.Background(), srv.Client(), config{
		repo: "mschulkind-oss/goldfish", sha: testSHA, workflow: "ci.yml",
		requiredJobs: []string{"check"}, timeout: 5 * time.Second, pollInterval: time.Millisecond,
		apiBase: srv.URL, token: "tok",
	}, &log)
	if err == nil || !strings.Contains(err.Error(), `required job "check" missing`) {
		t.Fatalf("expected missing job error, got: %v", err)
	}
}

func TestSemverParseAndCompare(t *testing.T) {
	a, ok := parseSemver("v0.2.0")
	if !ok {
		t.Fatal("failed to parse v0.2.0")
	}
	b, ok := parseSemver("v0.1.9")
	if !ok {
		t.Fatal("failed to parse v0.1.9")
	}
	if compareSemver(a, b) <= 0 {
		t.Errorf("expected 0.2.0 > 0.1.9")
	}
	if _, ok := parseSemver("0.6.x"); ok {
		t.Errorf("0.6.x should not parse as semver")
	}
}

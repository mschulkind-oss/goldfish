// Command release-gate verifies that an exact commit SHA has a green CI
// workflow run (optionally dispatching one if missing or cancelled) before
// tagging a release.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type config struct {
	repo              string
	sha               string
	workflow          string
	requiredJobs      []string
	dispatchOnMissing bool
	timeout           time.Duration
	pollInterval      time.Duration
	apiBase           string
	token             string
	checkTag          string
}

type workflowRunsResponse struct {
	WorkflowRuns []workflowRun `json:"workflow_runs"`
}

type workflowRun struct {
	ID         int64  `json:"id"`
	RunAttempt int    `json:"run_attempt"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	HeadSHA    string `json:"head_sha"`
	HTMLURL    string `json:"html_url"`
	CreatedAt  string `json:"created_at"`
}

type jobsResponse struct {
	Jobs []workflowJob `json:"jobs"`
}

type workflowJob struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	HTMLURL    string `json:"html_url"`
}

type tagRef struct {
	Ref    string `json:"ref"`
	Object struct {
		SHA string `json:"sha"`
	} `json:"object"`
}

func main() {
	cfg, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "release-gate: %v\n", err)
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.timeout)
	defer cancel()

	if err := run(ctx, &http.Client{Timeout: 30 * time.Second}, cfg, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "release-gate: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags(args []string) (config, error) {
	fs := flag.NewFlagSet("release-gate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var jobsRaw string
	cfg := config{}
	fs.StringVar(&cfg.repo, "repo", os.Getenv("GITHUB_REPOSITORY"), "owner/repo")
	fs.StringVar(&cfg.sha, "sha", "", "exact 40-char commit SHA")
	fs.StringVar(&cfg.workflow, "workflow", "ci.yml", "workflow file or ID")
	fs.StringVar(&jobsRaw, "required-jobs", "check", "comma-separated required job names")
	fs.BoolVar(&cfg.dispatchOnMissing, "dispatch-on-missing", false, "dispatch ci.yml for sha if missing or cancelled")
	fs.DurationVar(&cfg.timeout, "timeout", 15*time.Minute, "wait timeout")
	fs.DurationVar(&cfg.pollInterval, "poll-interval", 10*time.Second, "poll interval")
	fs.StringVar(&cfg.apiBase, "api-base", "https://api.github.com", "GitHub API base URL")
	fs.StringVar(&cfg.checkTag, "check-tag", "", "optional vX.Y.Z tag to verify monotonic semver against existing tags")

	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if strings.TrimSpace(cfg.repo) == "" {
		return cfg, errors.New("--repo (or GITHUB_REPOSITORY) is required")
	}
	if !isHex40(cfg.sha) {
		return cfg, fmt.Errorf("--sha must be a 40-char hex commit SHA, got %q", cfg.sha)
	}
	for _, j := range strings.Split(jobsRaw, ",") {
		if trimmed := strings.TrimSpace(j); trimmed != "" {
			cfg.requiredJobs = append(cfg.requiredJobs, trimmed)
		}
	}
	if len(cfg.requiredJobs) == 0 {
		return cfg, errors.New("--required-jobs must specify at least one job")
	}
	cfg.token = os.Getenv("GITHUB_TOKEN")
	if cfg.token == "" {
		cfg.token = os.Getenv("GH_TOKEN")
	}
	if cfg.token == "" {
		return cfg, errors.New("GITHUB_TOKEN or GH_TOKEN must be set")
	}
	cfg.apiBase = strings.TrimRight(cfg.apiBase, "/")
	return cfg, nil
}

func isHex40(s string) bool {
	if len(s) != 40 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func run(ctx context.Context, client *http.Client, cfg config, log io.Writer) error {
	if cfg.checkTag != "" {
		if err := verifyTagOrder(ctx, client, cfg); err != nil {
			return err
		}
	}

	dispatched := false
	for {
		runs, err := listRuns(ctx, client, cfg)
		if err != nil {
			return err
		}

		var latest *workflowRun
		if len(runs) > 0 {
			latest = &runs[0]
		}

		if latest == nil || latest.Conclusion == "cancelled" {
			if cfg.dispatchOnMissing && !dispatched {
				if latest == nil {
					fmt.Fprintf(log, "release-gate: no %s run for %s; dispatching workflow_dispatch\n", cfg.workflow, cfg.sha)
				} else {
					fmt.Fprintf(log, "release-gate: latest %s run %d for %s was cancelled; dispatching workflow_dispatch\n", cfg.workflow, latest.ID, cfg.sha)
				}
				if err := dispatchWorkflow(ctx, client, cfg); err != nil {
					return err
				}
				dispatched = true
				if err := sleepCtx(ctx, cfg.pollInterval); err != nil {
					return err
				}
				continue
			}
			if latest == nil {
				return fmt.Errorf("no %s run found for commit %s", cfg.workflow, cfg.sha)
			}
			return fmt.Errorf("latest %s run %d for %s was cancelled (%s)", cfg.workflow, latest.ID, cfg.sha, latest.HTMLURL)
		}

		if latest.Status != "completed" {
			fmt.Fprintf(log, "release-gate: waiting on %s run %d (attempt %d, status=%s)\n", cfg.workflow, latest.ID, latest.RunAttempt, latest.Status)
			if err := sleepCtx(ctx, cfg.pollInterval); err != nil {
				return err
			}
			continue
		}

		if latest.Conclusion != "success" {
			// Never retry a failed CI run automatically.
			return fmt.Errorf("%s run %d for %s finished with conclusion=%q (%s)", cfg.workflow, latest.ID, cfg.sha, latest.Conclusion, latest.HTMLURL)
		}

		if err := verifyRequiredJobs(ctx, client, cfg, *latest); err != nil {
			return err
		}
		fmt.Fprintf(log, "release-gate: verified %s run %d (attempt %d) for %s (%s)\n", cfg.workflow, latest.ID, latest.RunAttempt, cfg.sha, latest.HTMLURL)
		return nil
	}
}

func listRuns(ctx context.Context, client *http.Client, cfg config) ([]workflowRun, error) {
	u := fmt.Sprintf("%s/repos/%s/actions/workflows/%s/runs?head_sha=%s&per_page=10",
		cfg.apiBase, cfg.repo, url.PathEscape(cfg.workflow), url.QueryEscape(cfg.sha))
	var resp workflowRunsResponse
	if err := doJSON(ctx, client, cfg.token, http.MethodGet, u, nil, &resp); err != nil {
		return nil, fmt.Errorf("list workflow runs: %w", err)
	}
	var matching []workflowRun
	for _, r := range resp.WorkflowRuns {
		if strings.EqualFold(r.HeadSHA, cfg.sha) {
			matching = append(matching, r)
		}
	}
	return matching, nil
}

func dispatchWorkflow(ctx context.Context, client *http.Client, cfg config) error {
	u := fmt.Sprintf("%s/repos/%s/actions/workflows/%s/dispatches",
		cfg.apiBase, cfg.repo, url.PathEscape(cfg.workflow))
	payload := map[string]any{
		"ref": "main",
		"inputs": map[string]string{
			"sha": cfg.sha,
		},
	}
	return doJSON(ctx, client, cfg.token, http.MethodPost, u, payload, nil)
}

func verifyRequiredJobs(ctx context.Context, client *http.Client, cfg config, run workflowRun) error {
	attempt := run.RunAttempt
	if attempt < 1 {
		attempt = 1
	}
	u := fmt.Sprintf("%s/repos/%s/actions/runs/%d/attempts/%d/jobs?per_page=100",
		cfg.apiBase, cfg.repo, run.ID, attempt)
	var resp jobsResponse
	if err := doJSON(ctx, client, cfg.token, http.MethodGet, u, nil, &resp); err != nil {
		return fmt.Errorf("list jobs for run %d attempt %d: %w", run.ID, attempt, err)
	}
	byName := make(map[string]workflowJob, len(resp.Jobs))
	for _, j := range resp.Jobs {
		byName[j.Name] = j
	}
	for _, req := range cfg.requiredJobs {
		j, ok := byName[req]
		if !ok {
			return fmt.Errorf("required job %q missing from run %d attempt %d", req, run.ID, attempt)
		}
		if j.Status != "completed" || j.Conclusion != "success" {
			return fmt.Errorf("required job %q in run %d attempt %d is %s/%s (%s)", req, run.ID, attempt, j.Status, j.Conclusion, j.HTMLURL)
		}
	}
	return nil
}

func verifyTagOrder(ctx context.Context, client *http.Client, cfg config) error {
	targetVer, ok := parseSemver(cfg.checkTag)
	if !ok {
		return fmt.Errorf("--check-tag %q is not a valid vX.Y.Z semver tag", cfg.checkTag)
	}

	u := fmt.Sprintf("%s/repos/%s/git/matching-refs/tags/v", cfg.apiBase, cfg.repo)
	var refs []tagRef
	if err := doJSON(ctx, client, cfg.token, http.MethodGet, u, nil, &refs); err != nil {
		return fmt.Errorf("list tags: %w", err)
	}
	for _, ref := range refs {
		tagName := strings.TrimPrefix(ref.Ref, "refs/tags/")
		ver, ok := parseSemver(tagName)
		if !ok {
			continue
		}
		cmp := compareSemver(targetVer, ver)
		if cmp < 0 {
			return fmt.Errorf("target tag %s is older than existing tag %s", cfg.checkTag, tagName)
		}
		if cmp == 0 && !strings.EqualFold(ref.Object.SHA, cfg.sha) && ref.Object.SHA != "" {
			return fmt.Errorf("tag %s already exists at %s (expected %s)", cfg.checkTag, ref.Object.SHA, cfg.sha)
		}
	}
	return nil
}

type semver struct {
	major int
	minor int
	patch int
}

func parseSemver(tag string) (semver, bool) {
	s := strings.TrimPrefix(tag, "v")
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return semver{}, false
	}
	maj, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	pat, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil || maj < 0 || min < 0 || pat < 0 {
		return semver{}, false
	}
	return semver{major: maj, minor: min, patch: pat}, true
}

func compareSemver(a, b semver) int {
	if a.major != b.major {
		if a.major < b.major {
			return -1
		}
		return 1
	}
	if a.minor != b.minor {
		if a.minor < b.minor {
			return -1
		}
		return 1
	}
	if a.patch != b.patch {
		if a.patch < b.patch {
			return -1
		}
		return 1
	}
	return 0
}

func doJSON(ctx context.Context, client *http.Client, token, method, rawURL string, body any, out any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s -> HTTP %d: %s", method, rawURL, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out != nil && len(bytes.TrimSpace(raw)) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

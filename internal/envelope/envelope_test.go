package envelope

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepoExamplesValidate(t *testing.T) {
	matches, err := filepath.Glob(filepath.Join("..", "..", "examples", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) < 4 {
		t.Fatalf("expected at least 4 example files, got %d", len(matches))
	}
	for _, path := range matches {
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			_, errs := ParseAndValidate(raw)
			if len(errs) > 0 {
				t.Errorf("%s failed validation: %v", path, errs)
			}
		})
	}
}

func TestEmbeddedEnvelopeSupported(t *testing.T) {
	raw := []byte(`{
		"ok": false,
		"data": null,
		"error": {
			"code": "HOOK_REFUSED",
			"message": "pre-push refused",
			"details": {
				"decision_envelope": {
					"schema_version": 1,
					"decision": "blocked",
					"layer": "downstream-hook",
					"why": "pre-push hook rejected rewrite",
					"actor": "agent",
					"agent_next": ["mycli attest-rewrite"],
					"human_next": [],
					"downstream": {
						"source": "external",
						"trusted": false,
						"exit_code": 1,
						"stderr": "missing attestation"
					}
				}
			}
		}
	}`)

	env, errs := ParseAndValidate(raw)
	if len(errs) > 0 {
		t.Fatalf("unexpected validation errors: %v", errs)
	}
	if env.Layer != "downstream-hook" {
		t.Errorf("layer = %q, want downstream-hook", env.Layer)
	}
}

func TestRejectsBypassAndBrokenInvariants(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		wantSub string
	}{
		{
			name: "bypass flag --no-verify",
			payload: `{
				"schema_version": 1, "decision": "blocked", "layer": "precondition",
				"why": "hook blocked", "actor": "agent",
				"agent_next": ["git push --no-verify origin main"], "human_next": []
			}`,
			wantSub: "forbidden bypass flag",
		},
		{
			name: "human actor missing human_next",
			payload: `{
				"schema_version": 1, "decision": "ask", "layer": "policy",
				"why": "needs host approval", "actor": "human",
				"agent_next": [], "human_next": []
			}`,
			wantSub: "requires non-empty human_next",
		},
		{
			name: "downstream-hook missing downstream",
			payload: `{
				"schema_version": 1, "decision": "blocked", "layer": "downstream-hook",
				"why": "hook failed", "actor": "agent",
				"agent_next": ["fix-it"], "human_next": []
			}`,
			wantSub: "requires downstream object",
		},
		{
			name: "policy active standing with ask",
			payload: `{
				"schema_version": 1, "decision": "ask", "layer": "policy",
				"why": "already granted", "actor": "human",
				"agent_next": [], "human_next": ["yolo config apply"], "standing": "active"
			}`,
			wantSub: "must have decision == allow",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := ParseAndValidate([]byte(tc.payload))
			if len(errs) == 0 {
				t.Fatalf("expected error containing %q, got none", tc.wantSub)
			}
			joined := strings.Join(errs, "; ")
			if !strings.Contains(joined, tc.wantSub) {
				t.Errorf("errors %q do not contain %q", joined, tc.wantSub)
			}
		})
	}
}

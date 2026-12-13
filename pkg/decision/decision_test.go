package decision

import (
	"bytes"
	"encoding/json"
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
		base := filepath.Base(path)
		if base == "cli-schema-v1.json" || base == "data-provenance.json" || base == "doctor.json" {
			continue
		}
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

func TestRenderJSONAndHuman(t *testing.T) {
	trusted := false
	code := 1
	stderr := "hook rejected non-fast-forward"
	env := &DecisionEnvelope{
		SchemaVersion: 1,
		Decision:      "blocked",
		Layer:         "downstream-hook",
		Why:           "Pre-push hook blocked the rewrite.",
		Actor:         "agent",
		AgentNext:     []string{"mycli attest-rewrite"},
		HumanNext:     []string{},
		Standing:      "active",
		Downstream: &DownstreamOutput{
			Source:   "external",
			Trusted:  &trusted,
			ExitCode: &code,
			Stderr:   &stderr,
		},
	}

	// JSON mode round-trips cleanly through ParseAndValidate.
	var jbuf bytes.Buffer
	if err := env.Render(&jbuf, true); err != nil {
		t.Fatal(err)
	}
	parsed, errs := ParseAndValidate(jbuf.Bytes())
	if len(errs) > 0 {
		t.Fatalf("rendered JSON failed validation: %v", errs)
	}
	if parsed.Decision != "blocked" || parsed.ExitCode() != 4 {
		t.Errorf("unexpected parsed=%+v exit=%d", parsed, parsed.ExitCode())
	}

	// Human mode prints clear fields and fences untrusted downstream stderr.
	var hbuf bytes.Buffer
	if err := env.Render(&hbuf, false); err != nil {
		t.Fatal(err)
	}
	out := hbuf.String()
	for _, want := range []string{"Decision: blocked (downstream-hook)", "Why:", "Actor:    agent", "Next:     mycli attest-rewrite", "[external, untrusted]", stderr} {
		if !strings.Contains(out, want) {
			t.Errorf("human render missing %q:\n%s", want, out)
		}
	}
}

func TestActionResultDuality(t *testing.T) {
	t.Run("human streams lines immediately", func(t *testing.T) {
		var buf bytes.Buffer
		ar := NewActionResult(&buf, false)
		ar.Line("checking %s...", "mycli")
		if !strings.Contains(buf.String(), "checking mycli...") {
			t.Fatalf("expected immediate stream before Finish, got %q", buf.String())
		}
		if err := ar.Finish(true, "done"); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(buf.String(), "done") {
			t.Fatalf("expected summary in human output, got %q", buf.String())
		}
	})

	t.Run("json buffers until Finish and emits one valid object", func(t *testing.T) {
		var buf bytes.Buffer
		ar := NewActionResult(&buf, true)
		ar.Line("step 1")
		ar.Set("count", 3)
		if buf.Len() != 0 {
			t.Fatalf("expected zero stdout before Finish in JSON mode, got %q", buf.String())
		}
		if err := ar.Finish(true, "all good"); err != nil {
			t.Fatal(err)
		}
		var payload ActionPayload
		if err := json.Unmarshal(buf.Bytes(), &payload); err != nil {
			t.Fatalf("invalid JSON from Finish: %v\nraw: %s", err, buf.String())
		}
		if !payload.OK || payload.Summary != "all good" || len(payload.Steps) != 1 || payload.Data["count"] != float64(3) {
			t.Errorf("unexpected payload: %+v", payload)
		}
	})
}

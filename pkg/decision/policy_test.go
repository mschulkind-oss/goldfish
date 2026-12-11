package decision

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestPolicyTraceRoundTripAndRender(t *testing.T) {
	env := DecisionEnvelope{
		SchemaVersion: 1,
		Decision:      "ask",
		Layer:         "policy",
		Why:           "Public GitHub export requires human approval for internal tickets.",
		Actor:         "human",
		AgentNext:     []string{},
		HumanNext:     []string{"flapboard approve r-42"},
		Standing:      "missing",
		SideEffects:   "none",
	}
	env.SetPolicyTrace(PolicyTrace{
		MatchedRules: []PolicyRule{
			{
				ID:        "forbid-unapproved-public-export",
				Effect:    "require_human",
				Origin:    "hub",
				Owner:     "security-policy",
				Rationale: "Internal tickets cannot leave the workspace boundary without human review.",
			},
		},
	})

	var buf bytes.Buffer
	if err := env.Render(&buf, true); err != nil {
		t.Fatalf("Render json: %v", err)
	}
	parsed, errs := ParseAndValidate(buf.Bytes())
	if len(errs) > 0 {
		t.Fatalf("ParseAndValidate errs: %v", errs)
	}
	trace, ok := parsed.PolicyTrace()
	if !ok || len(trace.MatchedRules) != 1 {
		t.Fatalf("PolicyTrace() = %+v, ok=%v", trace, ok)
	}
	if trace.MatchedRules[0].ID != "forbid-unapproved-public-export" {
		t.Errorf("rule ID = %q", trace.MatchedRules[0].ID)
	}

	var human bytes.Buffer
	if err := parsed.Render(&human, false); err != nil {
		t.Fatalf("Render human: %v", err)
	}
	out := human.String()
	if strings.Contains(out, "\x1b") {
		t.Errorf("human output contains ANSI escape: %q", out)
	}
	for _, want := range []string{
		"Rule:     forbid-unapproved-public-export (origin=hub, owner=security-policy, effect=require_human)",
		"Reason:   Internal tickets cannot leave the workspace boundary without human review.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("human output missing %q in:\n%s", want, out)
		}
	}
}

func TestValidatePolicyRule(t *testing.T) {
	if errs := ValidatePolicyRule(&PolicyRule{ID: "r1", Origin: "hub"}); len(errs) != 0 {
		t.Errorf("unexpected errors for valid rule: %v", errs)
	}
	if errs := ValidatePolicyRule(&PolicyRule{ID: " ", Origin: ""}); len(errs) != 2 {
		t.Errorf("expected 2 errors, got %v", errs)
	}

	view := PolicyRulesView{
		Principal: "project:goldfish/agent",
		Rules:     []PolicyRule{{ID: "r1", Origin: "hub"}},
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"principal":"project:goldfish/agent"`) {
		t.Errorf("unexpected PolicyRulesView JSON: %s", raw)
	}
}

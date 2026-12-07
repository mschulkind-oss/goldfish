package check

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSelfConformanceLevel3(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "clicheck")
	build := exec.Command("go", "build", "-o", bin, "../../cmd/clicheck")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build clicheck: %v\n%s", err, out)
	}

	rep := Run(context.Background(), Options{
		Binary: bin,
		Level:  3,
		Probes: &ProbeConfig{
			Probes: []ExplainCase{
				{
					Name:           "allow-existing-binary",
					Args:           []string{"explain", "--json", "--", "check", bin},
					ExpectDecision: "allow",
					ExpectLayer:    "precondition",
					ExpectActor:    "agent",
				},
				{
					Name:             "blocked-missing-binary",
					Args:             []string{"explain", "--json", "--", "check", "definitely-not-a-real-binary-xyz"},
					ExpectDecision:   "blocked",
					ExpectLayer:      "precondition",
					ExpectActor:      "agent",
					AllowNonZeroExit: true,
				},
			},
		},
	})

	if !rep.OK {
		for _, f := range rep.Findings {
			if !f.OK {
				t.Errorf("FAIL %s: %s (fix: %s)", f.ID, f.Detail, f.Fix)
			}
		}
		t.Fatalf("clicheck self-conformance failed (%d passed, %d failed)", rep.Passed, rep.Failed)
	}
}

func TestDetectsBrokenL1CLI(t *testing.T) {
	script := filepath.Join(t.TempDir(), "badcli")
	content := "#!/bin/sh\n" +
		"touch .polluted\n" +
		"printf '\\033[31mUsage: badcli\\033[0m\\n'\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}

	rep := Run(context.Background(), Options{Binary: script, Level: 1})
	if rep.OK {
		t.Fatalf("expected broken CLI to fail L1 checks, got OK")
	}

	failed := map[string]bool{}
	for _, f := range rep.Findings {
		if !f.OK {
			failed[f.ID] = true
		}
	}
	for _, want := range []string{"l1-help-no-ansi", "l1-help-no-side-effects", "l1-unknown-subcommand-nonzero"} {
		if !failed[want] {
			t.Errorf("expected %s to fail, failed set = %v", want, failed)
		}
	}
}

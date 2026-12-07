package clitest

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func buildSelfBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "clicheck")
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/clicheck")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build clicheck: %v\n%s", err, out)
	}
	return bin
}

func TestHelpersAgainstClicheck(t *testing.T) {
	bin := buildSelfBinary(t)

	stdout, _, code := AssertZeroSideEffects(t, bin, "--help")
	if code != 0 {
		t.Fatalf("--help exited %d", code)
	}
	AssertNoANSI(t, stdout)

	AssertHintsResolve(t, bin, []string{
		"clicheck check yolo --level 1",
		"clicheck docs --output json",
		"clicheck version",
	})

	AssertConformance(t, ConformanceOptions{
		Binary: bin,
		Level:  3,
		Probes: &ProbeConfig{
			Probes: []ExplainCase{
				{
					Name:             "missing-binary",
					Args:             []string{"explain", "--json", "--", "check", "nonexistent-binary-xyz"},
					ExpectDecision:   "blocked",
					ExpectLayer:      "precondition",
					ExpectActor:      "agent",
					AllowNonZeroExit: true,
				},
			},
		},
	})
}

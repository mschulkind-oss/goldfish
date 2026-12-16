package check

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelfConformanceLevel3(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "goldfish")
	build := exec.Command("go", "build", "-o", bin, "../../cmd/goldfish")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build goldfish: %v\n%s", err, out)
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
		t.Fatalf("goldfish self-conformance failed (%d passed, %d failed)", rep.Passed, rep.Failed)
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

func TestRelativePathBinaryResolvesInIsolatedCwd(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(sub, "relcli")
	content := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--help\" ]; then\n" +
		"  printf 'Usage: relcli <cmd>\\n\\nExamples:\\n  relcli status\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"exit 2\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	for _, rel := range []string{"sub/relcli", "./sub/relcli"} {
		rep := Run(context.Background(), Options{Binary: rel, Level: 1})
		if !rep.OK {
			t.Fatalf("expected relative path %q to pass L1, got findings: %+v", rel, rep.Findings)
		}
	}
}

func TestInterpretedCLIViaPrefixArgsAndSchemaFlag(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "scripts")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	// Intentionally 0644 (not +x) — invoked via `sh scripts/mytool.sh`
	script := filepath.Join(sub, "mytool.sh")
	content := "case \"$1\" in\n" +
		"  --help)\n" +
		"    printf 'Usage: mytool.sh [flags]\\n\\nExamples:\\n  mytool.sh --check\\n'\n" +
		"    exit 0\n" +
		"    ;;\n" +
		"  --schema)\n" +
		"    printf '{\"name\":\"mytool\",\"version\":\"1.0.0\"}\\n'\n" +
		"    exit 0\n" +
		"    ;;\n" +
		"  *)\n" +
		"    exit 2\n" +
		"    ;;\n" +
		"esac\n"
	if err := os.WriteFile(script, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	rep := Run(context.Background(), Options{
		Binary: "sh",
		Args:   []string{"scripts/mytool.sh"},
		Level:  2,
	})
	if !rep.OK {
		t.Fatalf("expected interpreted CLI to pass L2 via --schema fallback, got findings: %+v", rep.Findings)
	}
	if rep.Binary != "sh scripts/mytool.sh" {
		t.Errorf("expected display binary 'sh scripts/mytool.sh', got %q", rep.Binary)
	}
}

func TestL1HelpPreviewAndL2SurfacesAllDiscoveryAttempts(t *testing.T) {
	script := filepath.Join(t.TempDir(), "tersecli")
	content := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--help\" ]; then\n" +
		"  printf 'tersecli does cool stuff\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"echo 'unknown flag' >&2\n" +
		"exit 2\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}

	rep := Run(context.Background(), Options{Binary: script, Level: 2})
	if rep.OK {
		t.Fatalf("expected tersecli to fail L1+L2")
	}

	byID := map[string]Finding{}
	for _, f := range rep.Findings {
		byID[f.ID] = f
	}
	usageF := byID["l1-help-usage"]
	if usageF.OK {
		t.Fatalf("expected l1-help-usage to fail")
	}
	if !strings.Contains(usageF.Detail, `first_line="tersecli does cool stuff"`) {
		t.Errorf("expected first_line preview in l1-help-usage detail, got %q", usageF.Detail)
	}
	if !strings.Contains(usageF.Detail, `case-insensitive "usage"`) {
		t.Errorf("expected pattern note in l1-help-usage detail, got %q", usageF.Detail)
	}

	discF := byID["l2-discovery-json"]
	if discF.OK {
		t.Fatalf("expected l2-discovery-json to fail")
	}
	for _, want := range []string{"[__schema]", "[docs --output json]", "[docs --json]", "[--schema]"} {
		if !strings.Contains(discF.Detail, want) {
			t.Errorf("expected %s in l2-discovery-json detail, got %q", want, discF.Detail)
		}
	}
}

func TestGoodCitizenAdvisoryProbes(t *testing.T) {
	// 1. Well-behaved CLI: handles read-only HOME/XDG_CACHE_HOME, has doctor --json, exits cleanly on SIGTERM.
	good := filepath.Join(t.TempDir(), "goodcli")
	goodContent := "#!/bin/sh\n" +
		"case \"$1\" in\n" +
		"  --help)\n" +
		"    printf 'Usage: goodcli <cmd>\\n\\nExamples:\\n  goodcli doctor --json\\n'\n" +
		"    exit 0\n" +
		"    ;;\n" +
		"  doctor)\n" +
		"    printf '{\"ok\":true,\"capabilities\":{\"required\":[],\"optional\":[\"ionice\"]}}\\n'\n" +
		"    exit 0\n" +
		"    ;;\n" +
		"  paths)\n" +
		"    printf '{\"paths\":[{\"name\":\"data\",\"path\":\"/tmp/x\",\"tier\":\"data\"}]}\\n'\n" +
		"    exit 0\n" +
		"    ;;\n" +
		"  serve)\n" +
		"    trap 'exit 0' TERM\n" +
		"    sleep 30 &\n" +
		"    child=$!\n" +
		"    trap 'kill $child 2>/dev/null; wait $child 2>/dev/null; exit 0' TERM\n" +
		"    wait $child\n" +
		"    ;;\n" +
		"  *)\n" +
		"    exit 2\n" +
		"    ;;\n" +
		"esac\n"
	if err := os.WriteFile(good, []byte(goodContent), 0o755); err != nil {
		t.Fatal(err)
	}

	rep := Run(context.Background(), Options{
		Binary:      good,
		Level:       1,
		GoodCitizen: true,
		Probes: &ProbeConfig{
			ShutdownProbe: &ShutdownCase{
				Args:    []string{"serve"},
				WaitMS:  150,
				GraceMS: 2000,
			},
		},
	})
	if !rep.OK {
		t.Fatalf("expected goodcli to pass L1, findings: %+v", rep.Findings)
	}
	if rep.AdvisoryPassed != 4 || rep.AdvisoryWarned != 0 {
		t.Fatalf("expected 4 advisory passed and 0 warned, got passed=%d warned=%d findings=%+v",
			rep.AdvisoryPassed, rep.AdvisoryWarned, rep.Findings)
	}

	// 2. CLI that passes L1 but lacks doctor --json (advisory warns without failing rep.OK).
	noDoc := filepath.Join(t.TempDir(), "nodoccli")
	noDocContent := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--help\" ]; then\n" +
		"  printf 'Usage: nodoccli <cmd>\\n\\nExamples:\\n  nodoccli run\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"exit 2\n"
	if err := os.WriteFile(noDoc, []byte(noDocContent), 0o755); err != nil {
		t.Fatal(err)
	}
	rep2 := Run(context.Background(), Options{
		Binary:      noDoc,
		Level:       1,
		GoodCitizen: true,
	})
	if !rep2.OK {
		t.Fatalf("advisory warnings must not fail rep.OK; got failed=%d findings=%+v", rep2.Failed, rep2.Findings)
	}
	if rep2.AdvisoryWarned != 2 {
		t.Fatalf("expected 2 advisory warnings (gc-doctor-json, gc-paths-json), got %d findings=%+v", rep2.AdvisoryWarned, rep2.Findings)
	}

	// 3. CLI exposing manual-only `gc --help` gets an advisory warning on gc-auto-retention,
	// while a CLI documenting automatic retention caps passes gc-auto-retention.
	manualGC := filepath.Join(t.TempDir(), "manualgc")
	manualGCContent := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--help\" ]; then\n" +
		"  printf 'Usage: manualgc <cmd>\\n\\nExamples:\\n  manualgc gc\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"if [ \"$1\" = \"gc\" ] && [ \"$2\" = \"--help\" ]; then\n" +
		"  printf 'Usage: manualgc gc\\n\\nDeletes old snapshots in this checkout.\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"exit 2\n"
	if err := os.WriteFile(manualGC, []byte(manualGCContent), 0o755); err != nil {
		t.Fatal(err)
	}
	repManual := Run(context.Background(), Options{Binary: manualGC, Level: 1, GoodCitizen: true})
	if !repManual.OK {
		t.Fatalf("advisory gc-auto-retention warning must not fail rep.OK")
	}
	foundWarn := false
	for _, f := range repManual.Findings {
		if f.ID == "gc-auto-retention" && f.Advisory && !f.OK {
			foundWarn = true
		}
	}
	if !foundWarn {
		t.Fatalf("expected advisory warning gc-auto-retention for manual-only gc, got %+v", repManual.Findings)
	}

	autoGC := filepath.Join(t.TempDir(), "autogc")
	autoGCContent := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--help\" ]; then\n" +
		"  printf 'Usage: autogc <cmd>\\n\\nExamples:\\n  autogc gc\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"if [ \"$1\" = \"gc\" ] && [ \"$2\" = \"--help\" ]; then\n" +
		"  printf 'Usage: autogc gc\\n\\nAuto-prunes on write with default retention cap and headroom floor.\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"exit 2\n"
	if err := os.WriteFile(autoGC, []byte(autoGCContent), 0o755); err != nil {
		t.Fatal(err)
	}
	repAuto := Run(context.Background(), Options{Binary: autoGC, Level: 1, GoodCitizen: true})
	foundPass := false
	for _, f := range repAuto.Findings {
		if f.ID == "gc-auto-retention" && f.Advisory && f.OK {
			foundPass = true
		}
	}
	if !foundPass {
		t.Fatalf("expected advisory pass gc-auto-retention for auto-GC tool, got %+v", repAuto.Findings)
	}
}

func findFinding(t *testing.T, rep Report, id string) Finding {
	t.Helper()
	for _, f := range rep.Findings {
		if f.ID == id {
			return f
		}
	}
	t.Fatalf("finding %q not found in %+v", id, rep.Findings)
	return Finding{}
}

func TestRound1SurveyCheckFixes(t *testing.T) {
	t.Run("timeout formatted explicitly in gc-doctor-json", func(t *testing.T) {
		bin := filepath.Join(t.TempDir(), "slowdoc")
		script := "#!/bin/sh\n" +
			"case \"$1\" in\n" +
			"  --help) printf 'Usage: slowdoc\\nExamples:\\n  slowdoc run\\n'; exit 0 ;;\n" +
			"  doctor) sleep 2; exit 0 ;;\n" +
			"  *) exit 2 ;;\n" +
			"esac\n"
		if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		rep := Run(context.Background(), Options{
			Binary:      bin,
			Level:       1,
			GoodCitizen: true,
			Timeout:     100 * 1e6, // 100ms
		})
		f := findFinding(t, rep, "gc-doctor-json")
		if f.OK {
			t.Fatalf("expected gc-doctor-json to warn on timeout")
		}
		if !strings.Contains(f.Detail, "timed out after") {
			t.Errorf("expected 'timed out after' in detail, got %q", f.Detail)
		}
	})

	t.Run("non-zero valid JSON accepted in gc-doctor-json", func(t *testing.T) {
		bin := filepath.Join(t.TempDir(), "unhealthydoc")
		script := "#!/bin/sh\n" +
			"case \"$1\" in\n" +
			"  --help) printf 'Usage: unhealthydoc\\nExamples:\\n  unhealthydoc doctor --json\\n'; exit 0 ;;\n" +
			"  doctor) printf '{\"ok\":false,\"reason\":\"hub unreachable\"}\\n'; exit 1 ;;\n" +
			"  *) exit 2 ;;\n" +
			"esac\n"
		if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		rep := Run(context.Background(), Options{
			Binary:      bin,
			Level:       1,
			GoodCitizen: true,
		})
		f := findFinding(t, rep, "gc-doctor-json")
		if !f.OK {
			t.Fatalf("expected non-zero valid JSON to pass gc-doctor-json, got %+v", f)
		}
		if !strings.Contains(f.Detail, "exit=1, unhealthy in isolated HOME") {
			t.Errorf("expected unhealthy exit note in detail, got %q", f.Detail)
		}
	})

	t.Run("baseline failing --help skips 0555 blame and surfaces stderr", func(t *testing.T) {
		bin := filepath.Join(t.TempDir(), "stderrhelp")
		script := "#!/bin/sh\n" +
			"if [ \"$1\" = \"--help\" ]; then\n" +
			"  printf 'usage: stderrhelp <cmd>\\n' >&2\n" +
			"  exit 1\n" +
			"fi\n" +
			"exit 2\n"
		if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		rep := Run(context.Background(), Options{
			Binary:      bin,
			Level:       1,
			GoodCitizen: true,
		})
		usageF := findFinding(t, rep, "l1-help-usage")
		if usageF.OK {
			t.Fatalf("expected l1-help-usage to fail")
		}
		if !strings.Contains(usageF.Detail, "stderr_bytes=") || !strings.Contains(usageF.Detail, "written to stderr instead of stdout") {
			t.Errorf("expected stderr diagnostics in l1-help-usage, got %q", usageF.Detail)
		}

		roF := findFinding(t, rep, "gc-readonly-cache-home")
		if roF.OK {
			t.Fatalf("expected gc-readonly-cache-home not to pass when baseline --help failed")
		}
		if !strings.Contains(roF.Detail, "skipped: baseline --help already exited 1") {
			t.Errorf("expected baseline-skip detail, got %q", roF.Detail)
		}
	})

	t.Run("launcher wrapper writing home/.local gets wrapper fix hint", func(t *testing.T) {
		bin := filepath.Join(t.TempDir(), "launchwrap")
		script := "#!/bin/sh\n" +
			"mkdir -p \"$HOME/.local/bin\"\n" +
			"printf 'Usage: launchwrap\\nExamples:\\n  launchwrap run\\n'\n" +
			"exit 0\n"
		if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		rep := Run(context.Background(), Options{Binary: bin, Level: 1})
		f := findFinding(t, rep, "l1-help-no-side-effects")
		if f.OK {
			t.Fatalf("expected l1-help-no-side-effects to fail")
		}
		if !strings.Contains(f.Fix, "launcher wrapper writing into $HOME/.local") {
			t.Errorf("expected launcher wrapper hint in Fix, got %q", f.Fix)
		}
	})

	t.Run("gc-paths-json passes on clean JSON and warns when missing", func(t *testing.T) {
		binWithPaths := filepath.Join(t.TempDir(), "withpaths")
		scriptWithPaths := "#!/bin/sh\n" +
			"case \"$1\" in\n" +
			"  --help) printf 'Usage: withpaths\\nExamples:\\n  withpaths paths --json\\n'; exit 0 ;;\n" +
			"  paths) printf '{\"paths\":[{\"name\":\"data\",\"path\":\"/tmp/x\",\"tier\":\"data\"}]}\\n'; exit 0 ;;\n" +
			"  *) exit 2 ;;\n" +
			"esac\n"
		if err := os.WriteFile(binWithPaths, []byte(scriptWithPaths), 0o755); err != nil {
			t.Fatal(err)
		}
		rep := Run(context.Background(), Options{Binary: binWithPaths, Level: 1, GoodCitizen: true})
		f := findFinding(t, rep, "gc-paths-json")
		if !f.OK || !f.Advisory {
			t.Fatalf("expected gc-paths-json advisory pass, got %+v", f)
		}

		binWithoutPaths := filepath.Join(t.TempDir(), "nopaths")
		scriptWithoutPaths := "#!/bin/sh\n" +
			"if [ \"$1\" = \"--help\" ]; then\n" +
			"  printf 'Usage: nopaths\\nExamples:\\n  nopaths run\\n'\n" +
			"  exit 0\n" +
			"fi\n" +
			"exit 2\n"
		if err := os.WriteFile(binWithoutPaths, []byte(scriptWithoutPaths), 0o755); err != nil {
			t.Fatal(err)
		}
		repNo := Run(context.Background(), Options{Binary: binWithoutPaths, Level: 1, GoodCitizen: true})
		fNo := findFinding(t, repNo, "gc-paths-json")
		if fNo.OK || !fNo.Advisory {
			t.Fatalf("expected gc-paths-json advisory warning when missing, got %+v", fNo)
		}
	})
}

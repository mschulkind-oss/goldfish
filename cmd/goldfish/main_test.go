package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mschulkind-oss/goldfish/internal/check"
)

func TestInitStdoutAndFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"init", "--stdout"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("init --stdout exited %d: %s", code, errBuf.String())
	}
	var pc check.ProbeConfig
	if err := json.Unmarshal(out.Bytes(), &pc); err != nil {
		t.Fatalf("invalid JSON from init --stdout: %v", err)
	}
	if len(pc.DiscoveryArgs) == 0 || len(pc.Probes) == 0 {
		t.Errorf("expected populated starter ProbeConfig, got %+v", pc)
	}

	// File creation in a temp working directory, refusing to overwrite existing.
	dir := t.TempDir()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"init"}, &out, &errBuf); code != 0 {
		t.Fatalf("init exited %d: %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "goldfish.json")); err != nil {
		t.Fatalf("expected goldfish.json to exist: %v", err)
	}

	// Second run refuses to overwrite.
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"init"}, &out, &errBuf); code == 0 {
		t.Fatalf("expected second init to fail when goldfish.json exists")
	}
	if !strings.Contains(errBuf.String(), "already exists") {
		t.Errorf("expected 'already exists' message, got %q", errBuf.String())
	}
}

func TestInvalidTimeoutRejected(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"check", "sh", "--timeout", "notaduration"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("expected exit 2 on invalid --timeout, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "invalid --timeout") {
		t.Errorf("expected invalid --timeout error, got %q", errBuf.String())
	}
}

func TestCheckMultiBinaryAndDirAndDashDash(t *testing.T) {
	dir := t.TempDir()
	scriptBody := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--help\" ]; then\n" +
		"  printf 'Usage: tool <cmd>\\n\\nExamples:\\n  tool status\\n'\n" +
		"  exit 0\n" +
		"fi\n" +
		"exit 2\n"
	binA := filepath.Join(dir, "tool-a")
	binB := filepath.Join(dir, "tool-b")
	if err := os.WriteFile(binA, []byte(scriptBody), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binB, []byte(scriptBody), 0o755); err != nil {
		t.Fatal(err)
	}

	// Single binary JSON includes schema_version and goldfish_version.
	var out, errBuf bytes.Buffer
	if code := run([]string{"check", binA, "--level", "1", "--output", "json"}, &out, &errBuf); code != 0 {
		t.Fatalf("single check exited %d: %s", code, errBuf.String())
	}
	var single check.Report
	if err := json.Unmarshal(out.Bytes(), &single); err != nil {
		t.Fatalf("unmarshal single Report: %v\n%s", err, out.String())
	}
	if single.SchemaVersion != 1 || single.GoldfishVersion != version {
		t.Errorf("expected schema_version=1 goldfish_version=%q, got %+v", version, single)
	}

	// Multi-binary positional args emit BatchReport.
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"check", binA, binB, "--level", "1", "--output", "json"}, &out, &errBuf); code != 0 {
		t.Fatalf("multi check exited %d: %s", code, errBuf.String())
	}
	var batch check.BatchReport
	if err := json.Unmarshal(out.Bytes(), &batch); err != nil {
		t.Fatalf("unmarshal BatchReport: %v\n%s", err, out.String())
	}
	if !batch.OK || batch.TotalBinaries != 2 || batch.PassedBinaries != 2 || batch.SchemaVersion != 1 || batch.GoldfishVersion != version {
		t.Errorf("unexpected BatchReport: %+v", batch)
	}

	// --dir mode scans executables in dir.
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"check", "--dir", dir, "--level", "1", "--output", "json"}, &out, &errBuf); code != 0 {
		t.Fatalf("--dir check exited %d: %s", code, errBuf.String())
	}
	var dirBatch check.BatchReport
	if err := json.Unmarshal(out.Bytes(), &dirBatch); err != nil {
		t.Fatalf("unmarshal --dir BatchReport: %v\n%s", err, out.String())
	}
	if !dirBatch.OK || dirBatch.TotalBinaries != 2 {
		t.Errorf("unexpected --dir BatchReport: %+v", dirBatch)
	}

	// Interpreted CLI via `-- sh <script>`.
	interpScript := filepath.Join(t.TempDir(), "script.sh")
	if err := os.WriteFile(interpScript, []byte(scriptBody), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"check", "--level", "1", "--output", "json", "--", "sh", interpScript}, &out, &errBuf); code != 0 {
		t.Fatalf("-- sh check exited %d: %s\n%s", code, errBuf.String(), out.String())
	}
	var interpRep check.Report
	if err := json.Unmarshal(out.Bytes(), &interpRep); err != nil {
		t.Fatalf("unmarshal interpreted Report: %v", err)
	}
	if !interpRep.OK {
		t.Errorf("expected interpreted CLI to pass L1, got %+v", interpRep)
	}

	// Multi-binary --good-citizen --json aggregates advisory_passed / advisory_warned.
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"check", binA, binB, "--level", "1", "--good-citizen", "--json"}, &out, &errBuf); code != 0 {
		t.Fatalf("multi --good-citizen --json exited %d: %s", code, errBuf.String())
	}
	var gcBatch check.BatchReport
	if err := json.Unmarshal(out.Bytes(), &gcBatch); err != nil {
		t.Fatalf("unmarshal gc BatchReport: %v\n%s", err, out.String())
	}
	if !gcBatch.OK || gcBatch.TotalBinaries != 2 || gcBatch.AdvisoryPassed == 0 || gcBatch.AdvisoryWarned == 0 || len(gcBatch.Reports) != 2 {
		t.Errorf("unexpected gc BatchReport: %+v", gcBatch)
	}
}

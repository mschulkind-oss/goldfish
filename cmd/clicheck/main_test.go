package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mschulkind-oss/agent-cli-spec/internal/check"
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
	if _, err := os.Stat(filepath.Join(dir, "clicheck.json")); err != nil {
		t.Fatalf("expected clicheck.json to exist: %v", err)
	}

	// Second run refuses to overwrite.
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"init"}, &out, &errBuf); code == 0 {
		t.Fatalf("expected second init to fail when clicheck.json exists")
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

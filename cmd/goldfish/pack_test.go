package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestPackManifestBuildsRelocatableBinary(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(repoRoot, "pack.toml"))
	if err != nil {
		t.Fatalf("read pack.toml: %v", err)
	}
	content := string(raw)

	if !strings.Contains(content, `from = "."`) {
		t.Fatalf("pack.toml must set from = \".\" so yolo materializes the Go module; got:\n%s", content)
	}
	if !strings.Contains(content, `run = "bin/goldfish"`) {
		t.Fatalf("pack.toml must set run = \"bin/goldfish\"; got:\n%s", content)
	}

	buildRe := regexp.MustCompile(`(?m)^build\s*=\s*'([^']+)'`)
	m := buildRe.FindStringSubmatch(content)
	if len(m) != 2 {
		t.Fatalf("pack.toml must define a single-quoted build command; got:\n%s", content)
	}
	buildCmd := m[1]
	if !strings.Contains(buildCmd, "-trimpath") {
		t.Fatalf("pack.toml build command must pass -trimpath; got: %s", buildCmd)
	}
	if !strings.Contains(buildCmd, "${GOCACHE:-") || !strings.Contains(buildCmd, "${GOMODCACHE:-") {
		t.Fatalf("pack.toml build command must respect pre-set GOCACHE and GOMODCACHE; got: %s", buildCmd)
	}

	// Execute the pack build recipe in an isolated temp dir pointing at the repo module,
	// so the test never leaves untracked build artifacts in the workspace.
	tmpDir := t.TempDir()
	for _, entry := range []string{"go.mod", "cmd", "internal", "pkg"} {
		if err := os.Symlink(filepath.Join(repoRoot, entry), filepath.Join(tmpDir, entry)); err != nil {
			t.Fatalf("symlink %s: %v", entry, err)
		}
	}

	cmd := exec.Command("sh", "-c", buildCmd)
	cmd.Dir = tmpDir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("pack build command failed: %v\n%s", err, out)
	}

	binPath := filepath.Join(tmpDir, "bin", "goldfish")
	if _, err := os.Stat(binPath); err != nil {
		t.Fatalf("expected built binary at %s: %v", binPath, err)
	}

	// Verify the built binary runs cleanly from an unrelated working directory.
	runCmd := exec.Command(binPath, "--version")
	runCmd.Dir = t.TempDir()
	out, err := runCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("goldfish --version failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "goldfish") {
		t.Fatalf("unexpected --version output: %q", string(out))
	}

	// Verify -trimpath stripped $HOME so yolo host can relocate the binary.
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		binBytes, err := os.ReadFile(binPath)
		if err != nil {
			t.Fatalf("read built binary: %v", err)
		}
		if bytes.Contains(binBytes, []byte(home)) {
			t.Fatalf("built binary embeds home directory %q (check -trimpath)", home)
		}
	}
}

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mschulkind-oss/agent-cli-spec/internal/check"
	"github.com/mschulkind-oss/agent-cli-spec/pkg/decision"
)

const version = "0.2.0-dev"

type commandSpec struct {
	Name    string `json:"name"`
	Group   string `json:"group"`
	Short   string `json:"short"`
	Usage   string `json:"usage"`
	Example string `json:"example"`
}

var commands = []commandSpec{
	{
		Name:    "check",
		Group:   "Verify a CLI",
		Short:   "Run black-box conformance checks against a binary (levels 1-3)",
		Usage:   "clicheck check <binary> [--level 1|2|3] [--probes file.json] [--timeout 10s] [--output table|json]",
		Example: "clicheck check yolo --level 1\n  clicheck check ./mytool --level 3 --probes probes.json --output json",
	},
	{
		Name:    "init",
		Group:   "Verify a CLI",
		Short:   "Write a starter clicheck.json probe config in the current directory",
		Usage:   "clicheck init [--stdout]",
		Example: "clicheck init\n  clicheck init --stdout",
	},
	{
		Name:    "explain",
		Group:   "Preflight",
		Short:   "Read-only preflight check emitting a DecisionEnvelope",
		Usage:   "clicheck explain [--json] -- <command...>",
		Example: "clicheck explain --json -- check yolo --level 1\n  clicheck explain --json -- check nonexistent --level 1",
	},
	{
		Name:    "docs",
		Group:   "Learn more",
		Short:   "List every command grouped by task (--output json for agents)",
		Usage:   "clicheck docs [--output table|json]",
		Example: "clicheck docs\n  clicheck docs --output json",
	},
	{
		Name:    "version",
		Group:   "Learn more",
		Short:   "Print version information",
		Usage:   "clicheck version [--output table|json]",
		Example: "clicheck version\n  clicheck version --output json",
	},
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printRootHelp(stderr)
		return 2
	}

	switch args[0] {
	case "--help", "-h", "help":
		printRootHelp(stdout)
		return 0
	case "__schema":
		return runSchema(stdout)
	case "version", "--version":
		return runVersion(args[1:], stdout, stderr)
	case "docs":
		return runDocs(args[1:], stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "explain":
		return runExplain(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\nRun 'clicheck docs' to list every command.\n", args[0])
		return 2
	}
}

func printRootHelp(w io.Writer) {
	fmt.Fprintln(w, "clicheck — black-box conformance runner for self-documenting & governed CLIs.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  clicheck <command> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Common commands:")
	for _, c := range commands {
		fmt.Fprintf(w, "  %-10s %s\n", c.Name, c.Short)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Examples:")
	fmt.Fprintln(w, "  clicheck check yolo --level 1")
	fmt.Fprintln(w, "  clicheck check ./mytool --level 3 --probes probes.json --output json")
	fmt.Fprintln(w, "  clicheck docs --output json")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Run 'clicheck <command> --help' for command flags, or 'clicheck docs' for the full index.")
}

func runSchema(stdout io.Writer) int {
	doc := map[string]any{
		"schemaVersion":        1,
		"name":                 "clicheck",
		"version":              version,
		"description":          "Black-box conformance runner for self-documenting & governed CLIs",
		"reservedMetaCommands": []string{"__schema"},
		"commands":             commands,
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(doc)
	return 0
}

func runVersion(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outputFmt := fs.String("output", "table", "Output format: table or json")
	asJSON := fs.Bool("json", false, "Shorthand for --output json")
	fs.Usage = func() {
		printCmdHelp(stdout, "version")
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *asJSON || *outputFmt == "json" {
		_ = json.NewEncoder(stdout).Encode(map[string]string{"name": "clicheck", "version": version})
		return 0
	}
	fmt.Fprintf(stdout, "clicheck %s\n", version)
	return 0
}

func runDocs(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("docs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outputFmt := fs.String("output", "table", "Output format: table or json")
	asJSON := fs.Bool("json", false, "Shorthand for --output json")
	fs.Usage = func() {
		printCmdHelp(stdout, "docs")
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *asJSON || *outputFmt == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"commands": commands})
		return 0
	}
	lastGroup := ""
	for _, c := range commands {
		if c.Group != lastGroup {
			if lastGroup != "" {
				fmt.Fprintln(stdout)
			}
			fmt.Fprintf(stdout, "%s:\n", c.Group)
			lastGroup = c.Group
		}
		fmt.Fprintf(stdout, "  %-10s %s\n", c.Name, c.Short)
	}
	return 0
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	var binary string
	var flagArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--help" || a == "-h" {
			printCmdHelp(stdout, "check")
			return 0
		}
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
			if !strings.Contains(a, "=") && a != "--json" && i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
			continue
		}
		if binary == "" {
			binary = a
		} else {
			flagArgs = append(flagArgs, a)
		}
	}

	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	level := fs.Int("level", 1, "Conformance level to check (1, 2, or 3)")
	probesPath := fs.String("probes", "", "Path to JSON probe file for L2/L3 checks (auto-loads ./clicheck.json if present)")
	timeoutStr := fs.String("timeout", "10s", "Per-probe timeout duration (e.g. 5s, 30s)")
	outputFmt := fs.String("output", "table", "Output format: table or json")
	asJSON := fs.Bool("json", false, "Shorthand for --output json")
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if binary == "" {
		fmt.Fprintln(stderr, "missing <binary> argument\nUsage: clicheck check <binary> [--level 1|2|3] [--probes file.json] [--timeout 10s] [--output table|json]")
		return 2
	}

	timeout, err := time.ParseDuration(*timeoutStr)
	if err != nil || timeout <= 0 {
		fmt.Fprintf(stderr, "invalid --timeout %q: must be a positive Go duration (e.g. 10s)\n", *timeoutStr)
		return 2
	}

	effectiveProbesPath := *probesPath
	if effectiveProbesPath == "" && *level >= 2 {
		if _, err := os.Stat("clicheck.json"); err == nil {
			effectiveProbesPath = "clicheck.json"
		}
	}

	var probes *check.ProbeConfig
	if effectiveProbesPath != "" {
		raw, err := os.ReadFile(effectiveProbesPath)
		if err != nil {
			fmt.Fprintf(stderr, "read probes file %q: %v\n", effectiveProbesPath, err)
			return 2
		}
		var pc check.ProbeConfig
		if err := json.Unmarshal(raw, &pc); err != nil {
			fmt.Fprintf(stderr, "parse probes file %q: %v\n", effectiveProbesPath, err)
			return 2
		}
		probes = &pc
	}

	rep := check.Run(context.Background(), check.Options{
		Binary:  binary,
		Level:   *level,
		Probes:  probes,
		Timeout: timeout,
	})

	if *asJSON || *outputFmt == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
	} else {
		fmt.Fprintf(stdout, "clicheck %s (level %d)\n", rep.Binary, rep.Level)
		for _, f := range rep.Findings {
			mark := "PASS"
			if !f.OK {
				mark = "FAIL"
			}
			fmt.Fprintf(stdout, "  [%s] %-30s %s\n", mark, f.ID, f.Detail)
			if !f.OK && f.Fix != "" {
				fmt.Fprintf(stdout, "         fix: %s\n", f.Fix)
			}
		}
		fmt.Fprintf(stdout, "\nSummary: %d passed, %d failed\n", rep.Passed, rep.Failed)
	}

	if !rep.OK {
		return 1
	}
	return 0
}

func runInit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	toStdout := fs.Bool("stdout", false, "Print starter clicheck.json to stdout instead of writing a file")
	fs.Usage = func() {
		printCmdHelp(stdout, "init")
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	starter := check.ProbeConfig{
		DiscoveryArgs: []string{"__schema"},
		Probes: []check.ExplainCase{
			{
				Name:             "preflight-example",
				Args:             []string{"explain", "--json", "--", "status"},
				ExpectDecision:   "allow",
				ExpectLayer:      "precondition",
				ExpectActor:      "agent",
				AllowNonZeroExit: false,
			},
		},
	}
	raw, err := json.MarshalIndent(starter, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "marshal starter config: %v\n", err)
		return 1
	}
	raw = append(raw, '\n')

	if *toStdout {
		_, _ = stdout.Write(raw)
		return 0
	}

	const target = "clicheck.json"
	if _, err := os.Stat(target); err == nil {
		fmt.Fprintf(stderr, "%s already exists; remove it or run 'clicheck init --stdout' to preview.\n", target)
		return 1
	}
	if err := os.WriteFile(target, raw, 0o644); err != nil {
		fmt.Fprintf(stderr, "write %s: %v\n", target, err)
		return 1
	}
	fmt.Fprintf(stdout, "Wrote %s\n", target)
	return 0
}

func runExplain(args []string, stdout, stderr io.Writer) int {
	asJSON := false
	var target []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--help" || args[i] == "-h" {
			printCmdHelp(stdout, "explain")
			return 0
		}
		if args[i] == "--json" {
			asJSON = true
			continue
		}
		if args[i] == "--" {
			target = args[i+1:]
			break
		}
		target = args[i:]
		break
	}

	var env decision.DecisionEnvelope
	if len(target) >= 2 && target[0] == "check" {
		bin := target[1]
		if _, err := exec.LookPath(bin); err != nil {
			env = decision.DecisionEnvelope{
				SchemaVersion: 1,
				Decision:      "blocked",
				Layer:         "precondition",
				Why:           fmt.Sprintf("Target binary %q is not executable or not found on PATH.", bin),
				Actor:         "agent",
				AgentNext:     []string{"clicheck docs"},
				HumanNext:     []string{},
				Standing:      "missing",
				SideEffects:   "none",
			}
		} else {
			env = decision.DecisionEnvelope{
				SchemaVersion: 1,
				Decision:      "allow",
				Layer:         "precondition",
				Why:           fmt.Sprintf("Target binary %q is resolvable and ready for black-box conformance checking.", bin),
				Actor:         "agent",
				AgentNext:     []string{fmt.Sprintf("clicheck check %s --level 1", bin)},
				HumanNext:     []string{},
				Standing:      "active",
				SideEffects:   "none",
			}
		}
	} else {
		env = decision.DecisionEnvelope{
			SchemaVersion: 1,
			Decision:      "deny",
			Layer:         "precondition",
			Why:           "Expected 'clicheck explain --json -- check <binary>'.",
			Actor:         "agent",
			AgentNext:     []string{"clicheck explain --json -- check yolo"},
			HumanNext:     []string{},
			Standing:      "not-applicable",
			SideEffects:   "none",
		}
	}

	_ = env.Render(stdout, asJSON)
	return env.ExitCode()
}

func printCmdHelp(w io.Writer, name string) {
	for _, c := range commands {
		if c.Name == name {
			fmt.Fprintf(w, "%s — %s\n\nUsage:\n  %s\n\nExamples:\n  %s\n", c.Name, c.Short, c.Usage, c.Example)
			return
		}
	}
	printRootHelp(w)
}

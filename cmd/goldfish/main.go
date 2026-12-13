package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/mschulkind-oss/goldfish/internal/check"
	"github.com/mschulkind-oss/goldfish/pkg/decision"
	"github.com/mschulkind-oss/goldfish/pkg/schema"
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
		Short:   "Run black-box conformance checks against one or more binaries (levels 1-3)",
		Usage:   "goldfish check <binary...> | --dir <dir> | -- <cmd> <args...> [--level 1|2|3] [--probes file.json] [--good-citizen] [--timeout 10s] [--output table|json]",
		Example: "goldfish check yolo --level 1\n  goldfish check ./bin/toolA ./bin/toolB --level 2 --output json\n  goldfish check --level 1 -- python3 scripts/mytool.py\n  goldfish check ./mytool --level 2 --good-citizen",
	},
	{
		Name:    "init",
		Group:   "Verify a CLI",
		Short:   "Write a starter goldfish.json probe config in the current directory",
		Usage:   "goldfish init [--stdout]",
		Example: "goldfish init\n  goldfish init --stdout",
	},
	{
		Name:    "explain",
		Group:   "Preflight",
		Short:   "Read-only preflight check emitting a DecisionEnvelope",
		Usage:   "goldfish explain [--json] -- <command...>",
		Example: "goldfish explain --json -- check yolo --level 1\n  goldfish explain --json -- check nonexistent --level 1",
	},
	{
		Name:    "docs",
		Group:   "Learn more",
		Short:   "List every command grouped by task (--output json for agents)",
		Usage:   "goldfish docs [--output table|json]",
		Example: "goldfish docs\n  goldfish docs --output json",
	},
	{
		Name:    "version",
		Group:   "Learn more",
		Short:   "Print version information",
		Usage:   "goldfish version [--output table|json]",
		Example: "goldfish version\n  goldfish version --output json",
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
		fmt.Fprintf(stderr, "unknown command %q\nRun 'goldfish docs' to list every command.\n", args[0])
		return 2
	}
}

func printRootHelp(w io.Writer) {
	fmt.Fprintln(w, "goldfish — conformance runner for CLIs humans and agents can use cold.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  goldfish <command> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Common commands:")
	for _, c := range commands {
		fmt.Fprintf(w, "  %-10s %s\n", c.Name, c.Short)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Examples:")
	fmt.Fprintln(w, "  goldfish check yolo --level 1")
	fmt.Fprintln(w, "  goldfish check ./mytool --level 3 --probes goldfish.json --output json")
	fmt.Fprintln(w, "  goldfish docs --output json")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Run 'goldfish <command> --help' for command flags, or 'goldfish docs' for the full index.")
}

func runSchema(stdout io.Writer) int {
	cmds := make([]schema.Command, 0, len(commands))
	for _, c := range commands {
		cmds = append(cmds, schema.Command{
			Name:    c.Name,
			Group:   c.Group,
			Short:   c.Short,
			Usage:   c.Usage,
			Example: c.Example,
		})
	}
	doc := schema.Document{
		SchemaVersion:        1,
		Name:                 "goldfish",
		Version:              version,
		Description:          "Conformance runner for CLIs humans and agents can use cold",
		ReservedMetaCommands: []string{"__schema"},
		Commands:             cmds,
	}
	if err := doc.WriteJSON(stdout); err != nil {
		return 1
	}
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
		_ = json.NewEncoder(stdout).Encode(map[string]string{"name": "goldfish", "version": version})
		return 0
	}
	fmt.Fprintf(stdout, "goldfish %s\n", version)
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
	var binaries []string
	var dashCmd []string
	var flagArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			dashCmd = args[i+1:]
			break
		}
		if a == "--help" || a == "-h" {
			printCmdHelp(stdout, "check")
			return 0
		}
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
			if !strings.Contains(a, "=") && a != "--json" && a != "--good-citizen" && i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
			continue
		}
		binaries = append(binaries, a)
	}

	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	level := fs.Int("level", 1, "Conformance level to check (1, 2, or 3)")
	probesPath := fs.String("probes", "", "Path to JSON probe file for L2/L3 checks (auto-loads ./goldfish.json if present)")
	dirPath := fs.String("dir", "", "Directory of executable binaries to check in batch mode")
	goodCitizen := fs.Bool("good-citizen", false, "Run opt-in advisory good-citizen probes (read-only cache/HOME, doctor --json, SIGTERM reaping)")
	timeoutStr := fs.String("timeout", "10s", "Per-probe timeout duration (e.g. 5s, 30s)")
	outputFmt := fs.String("output", "table", "Output format: table or json")
	asJSON := fs.Bool("json", false, "Shorthand for --output json")
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}

	timeout, err := time.ParseDuration(*timeoutStr)
	if err != nil || timeout <= 0 {
		fmt.Fprintf(stderr, "invalid --timeout %q: must be a positive Go duration (e.g. 10s)\n", *timeoutStr)
		return 2
	}

	effectiveProbesPath := *probesPath
	if effectiveProbesPath == "" && (*level >= 2 || *goodCitizen) {
		if _, err := os.Stat("goldfish.json"); err == nil {
			effectiveProbesPath = "goldfish.json"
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

	if *dirPath != "" {
		dirBins, err := findExecutablesInDir(*dirPath)
		if err != nil {
			fmt.Fprintf(stderr, "read --dir %q: %v\n", *dirPath, err)
			return 2
		}
		if len(dirBins) == 0 {
			fmt.Fprintf(stderr, "no executable files found in --dir %q\n", *dirPath)
			return 2
		}
		binaries = append(binaries, dirBins...)
	}

	// Interpreted command via `-- <cmd> <args...>`
	if len(dashCmd) > 0 {
		if len(binaries) > 0 {
			fmt.Fprintln(stderr, "cannot combine positional <binary> arguments with '-- <cmd> <args...>'")
			return 2
		}
		rep := check.Run(context.Background(), check.Options{
			Binary:          dashCmd[0],
			Args:            dashCmd[1:],
			Level:           *level,
			Probes:          probes,
			Timeout:         timeout,
			GoodCitizen:     *goodCitizen,
			GoldfishVersion: version,
		})
		return renderSingleReport(rep, *asJSON || *outputFmt == "json", stdout)
	}

	// ProbeConfig.Argv fallback when no binary argument was passed on CLI.
	if len(binaries) == 0 && probes != nil && len(probes.Argv) > 0 {
		rep := check.Run(context.Background(), check.Options{
			Binary:          probes.Argv[0],
			Args:            probes.Argv[1:],
			Level:           *level,
			Probes:          probes,
			Timeout:         timeout,
			GoodCitizen:     *goodCitizen,
			GoldfishVersion: version,
		})
		return renderSingleReport(rep, *asJSON || *outputFmt == "json", stdout)
	}

	if len(binaries) == 0 {
		fmt.Fprintln(stderr, "missing <binary> argument\nUsage: goldfish check <binary...> | --dir <dir> | -- <cmd> <args...> [--level 1|2|3] [--probes file.json] [--good-citizen] [--timeout 10s] [--output table|json]")
		return 2
	}

	// Single binary mode preserves the single-Report JSON schema.
	if len(binaries) == 1 && *dirPath == "" {
		rep := check.Run(context.Background(), check.Options{
			Binary:          binaries[0],
			Level:           *level,
			Probes:          probes,
			Timeout:         timeout,
			GoodCitizen:     *goodCitizen,
			GoldfishVersion: version,
		})
		return renderSingleReport(rep, *asJSON || *outputFmt == "json", stdout)
	}

	// Multi-binary batch mode.
	batch := check.BatchReport{
		SchemaVersion:   1,
		GoldfishVersion: version,
		Level:           *level,
		TotalBinaries:   len(binaries),
		Reports:         make([]check.Report, 0, len(binaries)),
	}
	for _, bin := range binaries {
		rep := check.Run(context.Background(), check.Options{
			Binary:          bin,
			Level:           *level,
			Probes:          probes,
			Timeout:         timeout,
			GoodCitizen:     *goodCitizen,
			GoldfishVersion: version,
		})
		batch.Reports = append(batch.Reports, rep)
		batch.PassedFindings += rep.Passed
		batch.FailedFindings += rep.Failed
		batch.AdvisoryPassed += rep.AdvisoryPassed
		batch.AdvisoryWarned += rep.AdvisoryWarned
		if rep.OK {
			batch.PassedBinaries++
		} else {
			batch.FailedBinaries++
		}
	}
	batch.OK = batch.FailedBinaries == 0

	if *asJSON || *outputFmt == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(batch)
	} else {
		for i, rep := range batch.Reports {
			if i > 0 {
				fmt.Fprintln(stdout)
			}
			printReportTable(rep, stdout)
		}
		if batch.AdvisoryPassed > 0 || batch.AdvisoryWarned > 0 {
			fmt.Fprintf(stdout, "\nBatch summary: %d/%d binaries passed (%d findings passed, %d failed; advisory: %d passed, %d warnings)\n",
				batch.PassedBinaries, batch.TotalBinaries, batch.PassedFindings, batch.FailedFindings, batch.AdvisoryPassed, batch.AdvisoryWarned)
		} else {
			fmt.Fprintf(stdout, "\nBatch summary: %d/%d binaries passed (%d findings passed, %d failed)\n",
				batch.PassedBinaries, batch.TotalBinaries, batch.PassedFindings, batch.FailedFindings)
		}
	}

	if !batch.OK {
		return 1
	}
	return 0
}

func renderSingleReport(rep check.Report, jsonMode bool, stdout io.Writer) int {
	if jsonMode {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
	} else {
		printReportTable(rep, stdout)
	}
	if !rep.OK {
		return 1
	}
	return 0
}

func printReportTable(rep check.Report, stdout io.Writer) {
	fmt.Fprintf(stdout, "goldfish %s (level %d)\n", rep.Binary, rep.Level)
	for _, f := range rep.Findings {
		mark := "PASS"
		if !f.OK {
			if f.Advisory {
				mark = "WARN"
			} else {
				mark = "FAIL"
			}
		}
		fmt.Fprintf(stdout, "  [%s] %-30s %s\n", mark, f.ID, f.Detail)
		if !f.OK && f.Fix != "" {
			fmt.Fprintf(stdout, "         fix: %s\n", f.Fix)
		}
	}
	if rep.AdvisoryPassed > 0 || rep.AdvisoryWarned > 0 {
		fmt.Fprintf(stdout, "\nSummary: %d passed, %d failed (advisory: %d passed, %d warnings)\n",
			rep.Passed, rep.Failed, rep.AdvisoryPassed, rep.AdvisoryWarned)
	} else {
		fmt.Fprintf(stdout, "\nSummary: %d passed, %d failed\n", rep.Passed, rep.Failed)
	}
}

func findExecutablesInDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var bins []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.Mode().IsRegular() && info.Mode()&0o111 != 0 {
			bins = append(bins, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(bins)
	return bins, nil
}

func runInit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	toStdout := fs.Bool("stdout", false, "Print starter goldfish.json to stdout instead of writing a file")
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

	const target = "goldfish.json"
	if _, err := os.Stat(target); err == nil {
		fmt.Fprintf(stderr, "%s already exists; remove it or run 'goldfish init --stdout' to preview.\n", target)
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
				AgentNext:     []string{"goldfish docs"},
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
				AgentNext:     []string{fmt.Sprintf("goldfish check %s --level 1", bin)},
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
			Why:           "Expected 'goldfish explain --json -- check <binary>'.",
			Actor:         "agent",
			AgentNext:     []string{"goldfish explain --json -- check yolo"},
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

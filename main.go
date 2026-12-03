// Command skill-evals validates golden-case suites for skills and agents and
// compares exported results between versions. It never runs a model.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const version = "1.0.0"

const usage = `skill-evals - golden-case evals for skills and agents, provider-neutral

Usage:
  skill-evals validate --cases cases.jsonl --rubric rubric.yaml [--out json|md]
  skill-evals score --cases cases.jsonl --results results.jsonl [--out json|md]
  skill-evals compare --base base.jsonl --head head.jsonl [--tolerance 0.05] [--out json|md]
  skill-evals --version | --help

Options:
  --out, --format  json or md (default md)
  --tolerance N    allowed score drop per criterion, 0..1 (default 0.05)
  --strict         warnings (R04, R05) also give exit 1

Files: cases.jsonl {"id","kind","prompt","criteria"}, results.jsonl
{"id","version","output","scores"}, rubric.yaml (criteria with anchors).
Reads exported files only; never calls a model or the network.
Exit codes: 0 clean, 1 regression or rule error, 2 usage or input error.
`

type options struct {
	out, cases, rubric, results, base, head string
	tol                                     float64
	strict                                  bool
}

func parseArgs(args []string) (options, error) {
	o := options{out: "md", tol: 0.05}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			return o, fmt.Errorf("unexpected argument %q", a)
		}
		name, val, has := a, "", false
		if k := strings.Index(a, "="); k > 0 {
			name, val, has = a[:k], a[k+1:], true
		}
		if name == "--strict" {
			o.strict = true
			continue
		}
		switch name {
		case "--out", "--format", "--cases", "--rubric", "--results", "--base", "--head", "--tolerance":
		default:
			return o, fmt.Errorf("unknown flag %s", name)
		}
		if !has {
			if i+1 >= len(args) {
				return o, fmt.Errorf("%s needs a value", name)
			}
			i++
			val = args[i]
		}
		switch name {
		case "--out", "--format":
			if val != "json" && val != "md" {
				return o, fmt.Errorf("%s must be json or md, got %q", name, val)
			}
			o.out = val
		case "--cases":
			o.cases = val
		case "--rubric":
			o.rubric = val
		case "--results":
			o.results = val
		case "--base":
			o.base = val
		case "--head":
			o.head = val
		case "--tolerance":
			f, err := strconv.ParseFloat(val, 64)
			if err != nil || f < 0 || f > 1 {
				return o, fmt.Errorf("--tolerance needs a number between 0 and 1, got %q", val)
			}
			o.tol = f
		}
	}
	return o, nil
}

func need(pairs ...string) error {
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] == "" {
			return fmt.Errorf("missing %s", pairs[i])
		}
	}
	return nil
}

func exitFor(fs []finding, strict bool) int {
	for _, f := range fs {
		if f.Severity == "error" || strict {
			return 1
		}
	}
	return 0
}

func emit(stdout io.Writer, out string, summary any, fs []finding, md func(io.Writer)) {
	if fs == nil {
		fs = []finding{}
	}
	if out == "json" {
		b, _ := json.MarshalIndent(report{Summary: summary, Findings: fs}, "", "  ")
		stdout.Write(append(b, '\n'))
		return
	}
	md(stdout)
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, usage)
		return 0
	case "--version":
		fmt.Fprintln(stdout, "skill-evals "+version)
		return 0
	}
	cmd := args[0]
	if cmd != "validate" && cmd != "score" && cmd != "compare" {
		fmt.Fprintf(stderr, "skill-evals: unknown command %q\n%s", cmd, usage)
		return 2
	}
	o, err := parseArgs(args[1:])
	if err == nil {
		switch cmd {
		case "validate":
			err = need("--cases", o.cases, "--rubric", o.rubric)
		case "score":
			err = need("--cases", o.cases, "--results", o.results)
		case "compare":
			err = need("--base", o.base, "--head", o.head)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "skill-evals: "+err.Error())
		return 2
	}
	code, err := execute(cmd, o, stdout)
	if err != nil {
		fmt.Fprintln(stderr, "skill-evals: "+err.Error())
		return 2
	}
	return code
}

func execute(cmd string, o options, stdout io.Writer) (int, error) {
	switch cmd {
	case "validate":
		cases, err := loadCases(o.cases)
		if err != nil {
			return 0, err
		}
		rub, err := loadRubric(o.rubric)
		if err != nil {
			return 0, err
		}
		fs := validateSuite(cases, rub)
		s := validateSummary{Cases: len(cases), Criteria: len(rub)}
		emit(stdout, o.out, s, fs, func(w io.Writer) { writeValidateMD(w, s, fs) })
		return exitFor(fs, o.strict), nil
	case "score":
		cases, err := loadCases(o.cases)
		if err != nil {
			return 0, err
		}
		rs, err := loadResults(o.results)
		if err != nil {
			return 0, err
		}
		s, fs := scoreRun(cases, rs)
		emit(stdout, o.out, s, fs, func(w io.Writer) { writeScoreMD(w, s, fs) })
		return exitFor(fs, o.strict), nil
	}
	b, err := loadResults(o.base)
	if err != nil {
		return 0, err
	}
	h, err := loadResults(o.head)
	if err != nil {
		return 0, err
	}
	s, fs := compareRuns(b, h, o.tol)
	emit(stdout, o.out, s, fs, func(w io.Writer) { writeCompareMD(w, s, fs) })
	return exitFor(fs, o.strict), nil
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

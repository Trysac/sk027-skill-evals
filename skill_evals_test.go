package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func cli(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	c := run(args, &o, &e)
	return c, o.String(), e.String()
}

func td(f string) string { return "testdata/" + f }

func mustCases(t *testing.T, f string) []evalCase {
	t.Helper()
	c, err := loadCases(td(f))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func mustRubric(t *testing.T, f string) []criterion {
	t.Helper()
	r, err := loadRubric(td(f))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func mustResults(t *testing.T, f string) []result {
	t.Helper()
	r, err := loadResults(td(f))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func has(fs []finding, rule, c string) bool {
	for _, f := range fs {
		if f.Rule == rule && (c == "" || f.Case == c) {
			return true
		}
	}
	return false
}

// unit

func TestR01(t *testing.T) {
	fs := validateSuite(mustCases(t, "cases-dup.jsonl"), mustRubric(t, "rubric.yaml"))
	if !has(fs, "SK027-R01", "pos-1") {
		t.Fatalf("%+v", fs)
	}
	if has(validateSuite(mustCases(t, "cases.jsonl"), mustRubric(t, "rubric.yaml")), "SK027-R01", "") {
		t.Fatal("clean suite flagged")
	}
}

func TestR02(t *testing.T) {
	fs := validateSuite(mustCases(t, "cases-nocrit.jsonl"), mustRubric(t, "rubric.yaml"))
	if !has(fs, "SK027-R02", "q-2") {
		t.Fatalf("%+v", fs)
	}
	fs = validateSuite(mustCases(t, "cases-unknown.jsonl"), mustRubric(t, "rubric.yaml"))
	if !has(fs, "SK027-R02", "q-3") {
		t.Fatal("unknown criterion")
	}
	if has(validateSuite(mustCases(t, "cases.jsonl"), mustRubric(t, "rubric.yaml")), "SK027-R02", "") {
		t.Fatal("clean suite flagged")
	}
}

func TestR03(t *testing.T) {
	_, fs := scoreRun(mustCases(t, "cases.jsonl"), mustResults(t, "results-mixed.jsonl"))
	if !has(fs, "SK027-R03", "q-1") {
		t.Fatalf("%+v", fs)
	}
	_, fs = scoreRun(mustCases(t, "cases.jsonl"), mustResults(t, "results-v1.jsonl"))
	if has(fs, "SK027-R03", "") {
		t.Fatal("single version flagged")
	}
}

func TestR04(t *testing.T) {
	fs := validateSuite(mustCases(t, "cases.jsonl"), mustRubric(t, "rubric-noanchors.yaml"))
	if !has(fs, "SK027-R04", "quality") || has(fs, "SK027-R04", "activation") {
		t.Fatalf("%+v", fs)
	}
	if has(validateSuite(mustCases(t, "cases.jsonl"), mustRubric(t, "rubric.yaml")), "SK027-R04", "") {
		t.Fatal("anchored rubric flagged")
	}
}

func TestR05(t *testing.T) {
	fs := validateSuite(mustCases(t, "cases-noneg.jsonl"), mustRubric(t, "rubric.yaml"))
	if !has(fs, "SK027-R05", "(suite)") {
		t.Fatalf("%+v", fs)
	}
	if has(validateSuite(mustCases(t, "cases.jsonl"), mustRubric(t, "rubric.yaml")), "SK027-R05", "") {
		t.Fatal("suite with negative flagged")
	}
}

func TestR06(t *testing.T) {
	_, fs := compareRuns(mustResults(t, "results-v1.jsonl"), mustResults(t, "results-v2-regress.jsonl"), 0.05)
	if !has(fs, "SK027-R06", "q-1") {
		t.Fatalf("%+v", fs)
	}
	_, fs = compareRuns(mustResults(t, "results-v1.jsonl"), mustResults(t, "results-v2-regress.jsonl"), 0.25)
	if has(fs, "SK027-R06", "") {
		t.Fatal("drop within tolerance flagged")
	}
	_, fs = compareRuns(mustResults(t, "results-v1.jsonl"), mustResults(t, "results-v2-same.jsonl"), 0.05)
	if has(fs, "SK027-R06", "") {
		t.Fatal("unchanged flagged")
	}
}

func TestR07(t *testing.T) {
	s, fs := scoreRun(mustCases(t, "cases.jsonl"), mustResults(t, "results-missing.jsonl"))
	if !has(fs, "SK027-R07", "neg-1") || s.Missing != 1 || s.Scored != 3 {
		t.Fatalf("%+v %+v", s, fs)
	}
	_, fs = scoreRun(mustCases(t, "cases.jsonl"), mustResults(t, "results-v1.jsonl"))
	if has(fs, "SK027-R07", "") {
		t.Fatal("full coverage flagged")
	}
	_, fs = compareRuns(mustResults(t, "results-v1.jsonl"), mustResults(t, "results-missing.jsonl"), 0.05)
	if !has(fs, "SK027-R07", "neg-1") {
		t.Fatal("missing in head")
	}
}

func TestCompareVerdicts(t *testing.T) {
	b := mustResults(t, "results-v1.jsonl")
	for f, want := range map[string]string{"results-v2-regress.jsonl": "regression", "results-v2-better.jsonl": "improved", "results-v2-same.jsonl": "unchanged"} {
		s, _ := compareRuns(b, mustResults(t, f), 0.05)
		if s.Verdict != want {
			t.Fatalf("%s: %s", f, s.Verdict)
		}
	}
}

func TestRoundingNoNoise(t *testing.T) {
	if fnum(0.8-0.6) != "0.2" {
		t.Fatal(fnum(0.8 - 0.6))
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := loadCases(td("invalid.jsonl")); err == nil {
		t.Fatal("invalid cases")
	}
	if _, err := loadResults(td("results-bad-score.jsonl")); err == nil {
		t.Fatal("score out of range")
	}
	if _, err := loadRubric(td("rubric-empty.yaml")); err == nil {
		t.Fatal("empty rubric")
	}
	if _, err := loadCases(td("nope.jsonl")); err == nil {
		t.Fatal("missing file")
	}
	var ie inputError
	_, err := loadCases(td("nope.jsonl"))
	if e, ok := err.(inputError); !ok || e.msg == "" {
		t.Fatal(ie)
	}
}

func TestParseArgs(t *testing.T) {
	if _, err := parseArgs([]string{"--tolerance", "2"}); err == nil {
		t.Fatal("tolerance range")
	}
	if _, err := parseArgs([]string{"--out", "xml"}); err == nil {
		t.Fatal("format")
	}
	o, err := parseArgs([]string{"--tolerance=0.1", "--format", "json", "--strict"})
	if err != nil || o.tol != 0.1 || o.out != "json" || !o.strict {
		t.Fatal(o, err)
	}
}

// e2e

func TestE2EVersionHelp(t *testing.T) {
	c, o, _ := cli("--version")
	if c != 0 || !strings.HasPrefix(o, "skill-evals ") {
		t.Fatal(c, o)
	}
	c, o, _ = cli("--help")
	if c != 0 || !strings.Contains(o, "Exit codes") {
		t.Fatal(c, o)
	}
}

func TestE2EValidSuite(t *testing.T) {
	c, o, _ := cli("validate", "--cases", td("cases.jsonl"), "--rubric", td("rubric.yaml"))
	if c != 0 || !strings.Contains(o, "No findings") {
		t.Fatal(c, o)
	}
}

func TestE2EDuplicateIDs(t *testing.T) {
	c, o, _ := cli("validate", "--cases", td("cases-dup.jsonl"), "--rubric", td("rubric.yaml"))
	if c != 1 || !strings.Contains(o, "SK027-R01") {
		t.Fatal(c, o)
	}
}

func TestE2ERegressionExit1(t *testing.T) {
	c, o, _ := cli("compare", "--base", td("results-v1.jsonl"), "--head", td("results-v2-regress.jsonl"), "--tolerance", "0.05")
	if c != 1 || !strings.Contains(o, "SK027-R06") || !strings.Contains(o, "verdict: regression") {
		t.Fatal(c, o)
	}
}

func TestE2EImprovementExit0(t *testing.T) {
	c, o, _ := cli("compare", "--base", td("results-v1.jsonl"), "--head", td("results-v2-better.jsonl"))
	if c != 0 || !strings.Contains(o, "verdict: improved") {
		t.Fatal(c, o)
	}
}

func TestE2EMixedVersions(t *testing.T) {
	c, o, _ := cli("score", "--cases", td("cases.jsonl"), "--results", td("results-mixed.jsonl"))
	if c != 1 || !strings.Contains(o, "SK027-R03") {
		t.Fatal(c, o)
	}
}

func TestE2EMissingResult(t *testing.T) {
	c, o, _ := cli("score", "--cases", td("cases.jsonl"), "--results", td("results-missing.jsonl"))
	if c != 1 || !strings.Contains(o, "SK027-R07 [error] neg-1") {
		t.Fatal(c, o)
	}
}

func TestE2EDeterministicJSON(t *testing.T) {
	args := []string{"compare", "--base", td("results-v1.jsonl"), "--head", td("results-v2-regress.jsonl"), "--out", "json"}
	_, a, _ := cli(args...)
	_, b, _ := cli(args...)
	if a != b {
		t.Fatal("not deterministic")
	}
	var r struct {
		Summary  map[string]any `json:"summary"`
		Findings []finding      `json:"findings"`
	}
	if err := json.Unmarshal([]byte(a), &r); err != nil || len(r.Findings) != 1 || r.Summary["verdict"] != "regression" {
		t.Fatal(err, a)
	}
}

func TestE2EScoreJSON(t *testing.T) {
	c, o, _ := cli("score", "--cases", td("cases.jsonl"), "--results", td("results-v1.jsonl"), "--out", "json")
	var r struct {
		Summary scoreSummary `json:"summary"`
	}
	if c != 0 || json.Unmarshal([]byte(o), &r) != nil || r.Summary.Scored != 4 || r.Summary.Version != "v1" {
		t.Fatal(c, o)
	}
}

func TestE2EStrictWarnings(t *testing.T) {
	c, _, _ := cli("validate", "--cases", td("cases-noneg.jsonl"), "--rubric", td("rubric.yaml"))
	if c != 0 {
		t.Fatal("warning only must exit 0")
	}
	c, _, _ = cli("validate", "--cases", td("cases-noneg.jsonl"), "--rubric", td("rubric.yaml"), "--strict")
	if c != 1 {
		t.Fatal("strict must exit 1")
	}
}

func TestE2EUsageAndInputErrors(t *testing.T) {
	for _, a := range [][]string{
		{}, {"bogus"}, {"validate"}, {"validate", "--cases", td("cases.jsonl")}, {"compare", "--base", "x"},
		{"score", "--nope", "1"}, {"compare", "--base", td("results-v1.jsonl"), "--head", td("results-v1.jsonl"), "--tolerance", "x"},
		{"validate", "--cases", td("invalid.jsonl"), "--rubric", td("rubric.yaml")},
		{"validate", "--cases", td("cases.jsonl"), "--rubric", td("rubric-empty.yaml")},
		{"score", "--cases", td("cases.jsonl"), "--results", td("nope.jsonl")},
		{"compare", "--base", td("results-bad-score.jsonl"), "--head", td("results-v1.jsonl")},
	} {
		if c, _, _ := cli(a...); c != 2 {
			t.Fatalf("%v gave %d", a, c)
		}
	}
}

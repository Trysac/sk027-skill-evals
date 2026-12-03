package main

import (
	"fmt"
	"sort"
)

type finding struct {
	Rule     string `json:"rule"`
	Case     string `json:"case"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

var severity = map[string]string{
	"SK027-R01": "error", "SK027-R02": "error", "SK027-R03": "error",
	"SK027-R04": "warning", "SK027-R05": "warning", "SK027-R06": "error", "SK027-R07": "error",
}

func mk(rule, c, msg string) finding {
	return finding{Rule: rule, Case: c, Severity: severity[rule], Message: msg}
}

func sortFindings(fs []finding) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		if a.Case != b.Case {
			return a.Case < b.Case
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Message < b.Message
	})
}

// validateSuite applies R01, R02, R04 and R05.
func validateSuite(cases []evalCase, rubric []criterion) []finding {
	var fs []finding
	known := map[string]bool{}
	for _, c := range rubric {
		known[c.Name] = true
		if c.Anchors < 2 {
			fs = append(fs, mk("SK027-R04", c.Name, fmt.Sprintf("rubric criterion %q has %d score anchors; define at least 2 (for example 0 and 1) so scores are comparable", c.Name, c.Anchors)))
		}
	}
	seen := map[string]bool{}
	neg := false
	for _, c := range cases {
		if seen[c.ID] {
			fs = append(fs, mk("SK027-R01", c.ID, fmt.Sprintf("case id %q is used more than once", c.ID)))
		}
		seen[c.ID] = true
		if c.Kind == "negative" {
			neg = true
		}
		if len(c.Criteria) == 0 {
			fs = append(fs, mk("SK027-R02", c.ID, "case has no expected criterion; list at least one rubric criterion in criteria"))
		}
		for _, k := range c.Criteria {
			if !known[k] {
				fs = append(fs, mk("SK027-R02", c.ID, fmt.Sprintf("case expects criterion %q that is not defined in the rubric", k)))
			}
		}
	}
	if !neg {
		fs = append(fs, mk("SK027-R05", "(suite)", "no negative activation case; add a prompt where the skill must stay silent"))
	}
	sortFindings(fs)
	return fs
}

// cleanResults keeps the rows of the primary version and reports R03 for the others.
func cleanResults(rs []result) ([]result, string, []finding) {
	pv := primaryVersion(rs)
	var keep []result
	var fs []finding
	for _, r := range rs {
		if r.Version != pv {
			fs = append(fs, mk("SK027-R03", r.ID, fmt.Sprintf("result is version %q but this file is mostly version %q; export one version per results file", r.Version, pv)))
			continue
		}
		keep = append(keep, r)
	}
	return keep, pv, fs
}

func index(rs []result) map[string]result {
	m := map[string]result{}
	for _, r := range rs {
		m[r.ID] = r
	}
	return m
}

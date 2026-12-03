package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

type report struct {
	Summary  any       `json:"summary"`
	Findings []finding `json:"findings"`
}

type caseScore struct {
	Case   string             `json:"case"`
	Kind   string             `json:"kind"`
	Mean   float64            `json:"mean"`
	Scores map[string]float64 `json:"scores"`
}

type scoreSummary struct {
	Version  string             `json:"version"`
	Cases    int                `json:"cases"`
	Scored   int                `json:"scored"`
	Missing  int                `json:"missing"`
	Overall  float64            `json:"overall"`
	Criteria map[string]float64 `json:"criteria"`
	PerCase  []caseScore        `json:"per_case"`
}

type delta struct {
	Case      string  `json:"case"`
	Criterion string  `json:"criterion"`
	Base      float64 `json:"base"`
	Head      float64 `json:"head"`
	Delta     float64 `json:"delta"`
	Status    string  `json:"status"`
}

type compareSummary struct {
	BaseVersion  string  `json:"base_version"`
	HeadVersion  string  `json:"head_version"`
	Tolerance    float64 `json:"tolerance"`
	Compared     int     `json:"cases_compared"`
	Regressions  int     `json:"regressions"`
	Improvements int     `json:"improvements"`
	Verdict      string  `json:"verdict"`
	Deltas       []delta `json:"deltas"`
}

type validateSummary struct {
	Cases    int `json:"cases"`
	Criteria int `json:"criteria"`
}

func scoreRun(cases []evalCase, rs []result) (scoreSummary, []finding) {
	keep, pv, fs := cleanResults(rs)
	idx := index(keep)
	s := scoreSummary{Version: pv, Cases: len(cases), Criteria: map[string]float64{}, PerCase: []caseScore{}}
	sum := map[string]float64{}
	cnt := map[string]int{}
	total, n := 0.0, 0
	for _, c := range cases {
		r, ok := idx[c.ID]
		if !ok {
			s.Missing++
			fs = append(fs, mk("SK027-R07", c.ID, "case has no result in this file; coverage is incomplete"))
			continue
		}
		s.Scored++
		cs := caseScore{Case: c.ID, Kind: c.Kind, Scores: map[string]float64{}}
		m := 0.0
		for k, v := range r.Scores {
			cs.Scores[k] = round4(v)
			m += v
			sum[k] += v
			cnt[k]++
		}
		if len(r.Scores) > 0 {
			cs.Mean = round4(m / float64(len(r.Scores)))
			total += cs.Mean
			n++
		}
		s.PerCase = append(s.PerCase, cs)
	}
	for k, v := range sum {
		s.Criteria[k] = round4(v / float64(cnt[k]))
	}
	if n > 0 {
		s.Overall = round4(total / float64(n))
	}
	sortFindings(fs)
	return s, fs
}

func compareRuns(base, head []result, tol float64) (compareSummary, []finding) {
	bk, bv, fs := cleanResults(base)
	hk, hv, fh := cleanResults(head)
	fs = append(fs, fh...)
	s := compareSummary{BaseVersion: bv, HeadVersion: hv, Tolerance: tol, Deltas: []delta{}}
	hi := index(hk)
	ids := []string{}
	bi := index(bk)
	for id := range bi {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		b := bi[id]
		h, ok := hi[id]
		if !ok {
			fs = append(fs, mk("SK027-R07", id, fmt.Sprintf("case has a result in base %q but none in head %q", bv, hv)))
			continue
		}
		s.Compared++
		for _, k := range sortedKeys(b.Scores) {
			hs, has := h.Scores[k]
			if !has {
				fs = append(fs, mk("SK027-R07", id, fmt.Sprintf("criterion %q is scored in base but not in head", k)))
				continue
			}
			d := round4(hs - b.Scores[k])
			dl := delta{Case: id, Criterion: k, Base: round4(b.Scores[k]), Head: round4(hs), Delta: d, Status: "same"}
			switch {
			case d < -tol:
				dl.Status = "regression"
				s.Regressions++
				fs = append(fs, mk("SK027-R06", id, fmt.Sprintf("criterion %q dropped %s (base %s, head %s), more than tolerance %s", k, fnum(-d), fnum(b.Scores[k]), fnum(hs), fnum(tol))))
			case d > tol:
				dl.Status = "improvement"
				s.Improvements++
			}
			s.Deltas = append(s.Deltas, dl)
		}
	}
	switch {
	case s.Regressions > 0:
		s.Verdict = "regression"
	case s.Improvements > 0:
		s.Verdict = "improved"
	default:
		s.Verdict = "unchanged"
	}
	sortFindings(fs)
	return s, fs
}

func writeFindings(w io.Writer, fs []finding) {
	if len(fs) == 0 {
		fmt.Fprintln(w, "No findings.")
		return
	}
	fmt.Fprintln(w, "## Findings")
	for _, f := range fs {
		fmt.Fprintf(w, "- %s [%s] %s: %s\n", f.Rule, f.Severity, f.Case, f.Message)
	}
}

func writeValidateMD(w io.Writer, s validateSummary, fs []finding) {
	fmt.Fprintf(w, "# Suite validation\n\nCases: %d | rubric criteria: %d\n\n", s.Cases, s.Criteria)
	writeFindings(w, fs)
}

func writeScoreMD(w io.Writer, s scoreSummary, fs []finding) {
	fmt.Fprintf(w, "# Score report\n\nVersion: %s | cases: %d | scored: %d | missing: %d | overall: %s\n\n", s.Version, s.Cases, s.Scored, s.Missing, fnum(s.Overall))
	if len(s.PerCase) > 0 {
		fmt.Fprintln(w, "| case | kind | mean | scores |")
		fmt.Fprintln(w, "|---|---|---:|---|")
		for _, c := range s.PerCase {
			var parts []string
			for _, k := range sortedKeys(c.Scores) {
				parts = append(parts, k+"="+fnum(c.Scores[k]))
			}
			fmt.Fprintf(w, "| %s | %s | %s | %s |\n", c.Case, c.Kind, fnum(c.Mean), strings.Join(parts, " "))
		}
		fmt.Fprintln(w, "\n| criterion | mean |")
		fmt.Fprintln(w, "|---|---:|")
		for _, k := range sortedKeys(s.Criteria) {
			fmt.Fprintf(w, "| %s | %s |\n", k, fnum(s.Criteria[k]))
		}
		fmt.Fprintln(w)
	}
	writeFindings(w, fs)
}

func writeCompareMD(w io.Writer, s compareSummary, fs []finding) {
	fmt.Fprintf(w, "# Comparison %s -> %s\n\nCases compared: %d | tolerance: %s | regressions: %d | improvements: %d | verdict: %s\n\n", s.BaseVersion, s.HeadVersion, s.Compared, fnum(s.Tolerance), s.Regressions, s.Improvements, s.Verdict)
	if len(s.Deltas) > 0 {
		fmt.Fprintln(w, "| case | criterion | base | head | delta | status |")
		fmt.Fprintln(w, "|---|---|---:|---:|---:|---|")
		for _, d := range s.Deltas {
			fmt.Fprintf(w, "| %s | %s | %s | %s | %s | %s |\n", d.Case, d.Criterion, fnum(d.Base), fnum(d.Head), fnum(d.Delta), d.Status)
		}
		fmt.Fprintln(w)
	}
	writeFindings(w, fs)
}

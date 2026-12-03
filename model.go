package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type evalCase struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Prompt   string   `json:"prompt"`
	Criteria []string `json:"criteria"`
}

type result struct {
	ID      string             `json:"id"`
	Version string             `json:"version"`
	Output  string             `json:"output"`
	Scores  map[string]float64 `json:"scores"`
	line    int
}

type criterion struct {
	Name    string
	Anchors int
}

// inputError marks problems that exit with code 2.
type inputError struct{ msg string }

func (e inputError) Error() string { return e.msg }

func bad(format string, a ...any) error { return inputError{fmt.Sprintf(format, a...)} }

func readLines(path string, each func(line int, raw []byte) error) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return bad("cannot read %s: %v", path, err)
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	n := 0
	for sc.Scan() {
		n++
		raw := bytes.TrimSpace(sc.Bytes())
		if len(raw) == 0 {
			continue
		}
		if err := each(n, raw); err != nil {
			return err
		}
	}
	return nil
}

func loadCases(path string) ([]evalCase, error) {
	var out []evalCase
	err := readLines(path, func(n int, raw []byte) error {
		var c evalCase
		if err := json.Unmarshal(raw, &c); err != nil {
			return bad("%s line %d: invalid JSON: %v", path, n, err)
		}
		if c.ID == "" {
			return bad("%s line %d: case has no id", path, n)
		}
		switch c.Kind {
		case "activation_positive":
			c.Kind = "positive"
		case "activation_negative":
			c.Kind = "negative"
		case "positive", "negative", "quality":
		default:
			return bad("%s line %d: kind must be positive, negative or quality, got %q", path, n, c.Kind)
		}
		out = append(out, c)
		return nil
	})
	if err == nil && len(out) == 0 {
		return nil, bad("%s has no cases", path)
	}
	return out, err
}

func loadResults(path string) ([]result, error) {
	var out []result
	err := readLines(path, func(n int, raw []byte) error {
		var r result
		if err := json.Unmarshal(raw, &r); err != nil {
			return bad("%s line %d: invalid JSON: %v", path, n, err)
		}
		if r.ID == "" {
			return bad("%s line %d: result has no id", path, n)
		}
		for k, v := range r.Scores {
			if v < 0 || v > 1 || math.IsNaN(v) {
				return bad("%s line %d: score %s=%v is outside 0..1", path, n, k, v)
			}
		}
		r.line = n
		out = append(out, r)
		return nil
	})
	if err == nil && len(out) == 0 {
		return nil, bad("%s has no results", path)
	}
	return out, err
}

// loadRubric reads a strict YAML subset:
//
//	criteria:
//	  - name: activation
//	    anchors:
//	      0: never activates
//	      1: always activates
func loadRubric(path string) ([]criterion, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, bad("cannot read %s: %v", path, err)
	}
	var out []criterion
	inAnchors, anchorIndent := false, 0
	seen := map[string]bool{}
	for i, raw := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		if k := strings.Index(raw, " #"); k >= 0 {
			raw = raw[:k]
		}
		t := strings.TrimSpace(raw)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if inAnchors && indent > anchorIndent {
			if k := strings.Index(t, ":"); k > 0 && strings.TrimSpace(t[k+1:]) != "" && len(out) > 0 {
				out[len(out)-1].Anchors++
			}
			continue
		}
		inAnchors = false
		switch {
		case t == "criteria:":
		case strings.HasPrefix(t, "- name:"):
			name := strings.Trim(strings.TrimSpace(strings.TrimPrefix(t, "- name:")), `"'`)
			if name == "" {
				return nil, bad("%s line %d: criterion has an empty name", path, i+1)
			}
			if seen[name] {
				return nil, bad("%s line %d: duplicate criterion %q", path, i+1, name)
			}
			seen[name] = true
			out = append(out, criterion{Name: name})
		case t == "anchors:":
			if len(out) == 0 {
				return nil, bad("%s line %d: anchors before any criterion", path, i+1)
			}
			inAnchors, anchorIndent = true, indent
		case strings.Contains(t, ":"):
			// other keys such as weight or description are ignored
		default:
			return nil, bad("%s line %d: cannot read %q (expected a criteria list)", path, i+1, t)
		}
	}
	if len(out) == 0 {
		return nil, bad("%s has no criteria", path)
	}
	return out, nil
}

func round4(f float64) float64 {
	return math.Round(f*10000) / 10000
}

func fnum(f float64) string { return strconv.FormatFloat(round4(f), 'f', -1, 64) }

func sortedKeys(m map[string]float64) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// primaryVersion is the most common version in a results file; ties go to the smallest string.
func primaryVersion(rs []result) string {
	n := map[string]int{}
	for _, r := range rs {
		n[r.Version]++
	}
	best, bc := "", -1
	for v, c := range n {
		if c > bc || (c == bc && v < best) {
			best, bc = v, c
		}
	}
	return best
}

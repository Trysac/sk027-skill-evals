# Architecture

## Overview

`skill-evals` (`sk027`) is a zero-dependency Go command-line tool. Design golden-case evals for a skill or agent, define rubrics, and compare runs of two versions to detect regressions. `skill-evals` reads exported files only: it never runs a model, never touches the network. Provider-neutral, deterministic, stdlib-only Go.

## Components

| Path | Role |
|---|---|
| `*.go` (root) | Package `main`: `main.go`, `model.go`, `report.go`, `rules.go`. |
| `testdata/` | Fixtures for unit and end-to-end tests. |
| `skill/` | Agent skill (`SKILL.md` and helper scripts) that wraps the CLI. |

Rules are identified as `SK027-Rnn`; [rules.md](rules.md) lists them and [usage.md](usage.md) shows
the commands, flags and exit codes.

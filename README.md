# sk027-skill-evals

Design golden-case evals for a skill or agent, define rubrics, and compare runs of two versions to detect regressions. `skill-evals` reads exported files only: it never runs a model, never touches the network. Provider-neutral, deterministic, stdlib-only Go.

## Install

```
go build -o skill-evals .      # Go 1.22+, no dependencies
```

Lite skill without compiling: copy `skill/skill-evals/` into your skills folder and run `awk -v tol=0.05 -f scripts/compare.awk v1.jsonl v2.jsonl`.

## Usage

```
skill-evals validate --cases cases.jsonl --rubric rubric.yaml
skill-evals score    --cases cases.jsonl --results results.jsonl
skill-evals compare  --base v1.jsonl --head v2.jsonl --tolerance 0.05
```

Add `--format json` (or `--out json`) for machine output, `--strict` to make warnings fail.

Example finding:

```
- SK027-R06 [error] q-1: criterion quality dropped 0.2 (0.8 -> 0.6), beyond tolerance 0.05
```

## Files

- cases.jsonl: `{"id","kind","prompt","criteria"}`, kind positive, negative or quality
- rubric.yaml: criteria with anchors
- results.jsonl: `{"id","version","output","scores"}`, scores 0 to 1, one version per file

## Rules

R01 duplicate case id, R02 case without criteria or with an unknown one, R03 mixed versions in a results file, R04 criterion with fewer than 2 anchors (warning), R05 no negative case (warning), R06 regression beyond tolerance, R07 case or criterion with no result. See [docs/rules.md](docs/rules.md).

## Exit codes

0 clean (or improved), 1 regression or rule error (warnings only with `--strict`), 2 usage or input error (bad flag, invalid JSON, score outside 0..1).

## More

- [docs/usage.md](docs/usage.md) CLI reference and related repositories
- [docs/rules.md](docs/rules.md) rules
- [docs/process-log.md](docs/process-log.md) how this was built
- [skill/](skill/skill-evals/) the free lite skill

MIT licensed. Output is identical across runs; no timestamps, no environment reads.

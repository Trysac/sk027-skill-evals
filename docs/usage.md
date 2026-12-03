# Usage

## Commands

```
skill-evals validate --cases cases.jsonl --rubric rubric.yaml [--format json|md] [--strict]
skill-evals score --cases cases.jsonl --results results.jsonl [--format json|md] [--strict]
skill-evals compare --base base.jsonl --head head.jsonl [--tolerance 0.05] [--format json|md] [--strict]
skill-evals --version | --help
```

| Flag | Default | Meaning |
|---|---|---|
| `--tolerance N` | 0.05 | allowed score drop per criterion, 0 to 1 |
| `--format`, `--out` | md | json or md |
| `--strict` | off | warnings (R04, R05) also give exit 1 |

## Workflow

1. `validate` the suite before running anything.
2. Run every case with your own harness, one results file per version.
3. `score` a file to find missing results (R07) or mixed versions (R03).
4. `compare` base against head; release only on exit 0.

JSON output: `{"summary": {...}, "findings": [{"rule","case","severity","message"}]}`, sorted, identical on every run.

## Rubric format

A small YAML subset: `criteria:` list of `- name:` with an `anchors:` map of score to description. Other keys are ignored.

## Related repositories

- u031-eval-harness-mini: runs the cases and produces the results files
- u131-eval-run-ledger: stores runs over time
- u132-eval-dashboard-static: dashboard of scores
- u036-eval-report-html: HTML report from results
- u037-golden-set-builder: builds golden sets
- u127-eval-dataset-splitter: splits datasets
- u228-rubric-builder: builds rubrics
- sk029 judge calibration is out of scope here; this tool consumes scores, it does not produce them.

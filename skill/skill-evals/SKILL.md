---
name: skill-evals
description: "Design golden-case evals for a skill or agent, define rubrics, and compare runs of two versions to detect regressions. Provider-neutral; works on exported result files. Use when changing a skill or agent prompt and needing proof it did not regress."
metadata:
  version: "1.0.0"
---

# Skill Evals

A skill without evals regresses silently. Keep a small set of golden cases, score every run against a rubric, and compare two versions before you release.

## When to use

- "How do I know my new skill version is not worse?"
- "Write test cases for this skill."
- "Compare the results of v1 and v2."

## When NOT to use

- Judging the path an agent took (tool calls, loops, policy violations): use agent-trajectory-evals.
- Calibrating an LLM judge against human labels: use llm-judge-calibration before trusting its scores.
- Running the model or the agent to produce results: the skill works on exported result files and never calls a provider.
- A skill that does not trigger at all: fix activation first with skill-trigger-writer.
- Load, latency or cost benchmarks: use llm-finops for spend and your own load tooling for latency.

## Flow

1. List what the skill must do and what it must not do.
2. Write cases: positive (must activate), negative (must not), quality (output judged). Add each with `sh scripts/new-case.sh cases.jsonl pos-1 positive "prompt" activation`.
3. Write a rubric from `templates/rubric.yaml`: every criterion has anchors (what 0, 0.5 and 1 look like).
4. Run each case with your own harness and export one results file per version: one JSON line per case with id, version, output and scores (0 to 1).
5. Compare: `awk -v tol=0.05 -f scripts/compare.awk v1.jsonl v2.jsonl`. Exit 1 means a regression or a case with no result.
6. Read every regression line, fix, rerun. Release only on exit 0.

## Rules of thumb

- At least one negative case per suite; activation bugs are usually false positives.
- Anchor every criterion; unanchored scores drift between judges.
- One version per results file; never mix.
- Keep ids stable so runs stay comparable.

See `references/` for case design and rubric writing, `templates/` for starting files. The full CLI (`skill-evals validate|score|compare`) adds rule checks R01 to R07.

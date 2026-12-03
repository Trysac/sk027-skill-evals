#!/bin/sh
# Local gate: format, vet, build, Go tests, lite scripts, determinism.
set -eu
cd "$(dirname "$0")/.."
test -z "$(gofmt -l .)" || { echo "gofmt needed"; gofmt -l .; exit 1; }
go vet ./...
go build -o bin/skill-evals .
go test ./... -count=1
sh -n skill/skill-evals/scripts/new-case.sh
rc=0; awk -v tol=0.05 -f skill/skill-evals/scripts/compare.awk testdata/results-v1.jsonl testdata/results-v2-regress.jsonl >/dev/null || rc=$?
[ "$rc" -eq 1 ] || { echo "lite compare should exit 1 on regression, got $rc"; exit 1; }
awk -v tol=0.05 -f skill/skill-evals/scripts/compare.awk testdata/results-v1.jsonl testdata/results-v2-better.jsonl >/dev/null
a=$(./bin/skill-evals compare --base testdata/results-v1.jsonl --head testdata/results-v2-regress.jsonl --out json || true)
b=$(./bin/skill-evals compare --base testdata/results-v1.jsonl --head testdata/results-v2-regress.jsonl --out json || true)
[ "$a" = "$b" ] || { echo "not deterministic"; exit 1; }
echo "check ok"

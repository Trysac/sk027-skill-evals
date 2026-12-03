# Compare two exported results files without compiling anything.
# Usage: awk -v tol=0.05 -f compare.awk base.jsonl head.jsonl
# Each line: {"id":"...","version":"...","scores":{"criterion":0.8,...}}
# Prints one line per criterion that changed beyond the tolerance, then a verdict.
# Exit 0 no regression, 1 regression or a case missing in head, 2 input error.
# No network, no environment reads.
function parse(line, file,    id, sc, rest, key, val, m) {
  if (!match(line, /"id" *: *"[^"]*"/)) return
  id = substr(line, RSTART, RLENGTH); sub(/^"id" *: *"/, "", id); sub(/"$/, "", id)
  if (!match(line, /"scores" *: *\{[^}]*\}/)) { seen[file, id] = 1; return }
  sc = substr(line, RSTART, RLENGTH); sub(/^"scores" *: *\{/, "", sc); sub(/\}$/, "", sc)
  seen[file, id] = 1
  if (file == 1) ids[id] = 1
  rest = sc
  while (match(rest, /"[^"]+" *: *-?[0-9.]+/)) {
    m = substr(rest, RSTART, RLENGTH)
    rest = substr(rest, RSTART + RLENGTH)
    key = m; sub(/" *:.*$/, "", key); sub(/^"/, "", key)
    val = m; sub(/^.*: */, "", val)
    score[file, id, key] = val + 0
    if (file == 1) crit[id] = crit[id] " " key
  }
}
BEGIN { if (tol == "") tol = 0.05; tol += 0 }
FNR == 1 { file++ }
{ parse($0, file) }
END {
  if (file != 2) { print "compare.awk: need two files (base head)" > "/dev/stderr"; exit 2 }
  reg = 0; imp = 0; miss = 0
  n = 0
  for (id in ids) order[++n] = id
  # insertion sort for a stable, sorted output
  for (i = 2; i <= n; i++) { v = order[i]; j = i - 1; while (j > 0 && order[j] > v) { order[j + 1] = order[j]; j-- } order[j + 1] = v }
  for (i = 1; i <= n; i++) {
    id = order[i]
    if (!((2, id) in seen)) { printf "MISSING %s has no result in head\n", id; miss++; continue }
    m = split(crit[id], ks, " ")
    for (k = 1; k <= m; k++) {
      c = ks[k]
      if (!((2, id, c) in score)) { printf "MISSING %s criterion %s not scored in head\n", id, c; miss++; continue }
      d = score[2, id, c] - score[1, id, c]
      if (d < -tol - 0.000001) { printf "REGRESSION %s %s base=%s head=%s delta=%.3f\n", id, c, score[1, id, c], score[2, id, c], d; reg++ }
      else if (d > tol + 0.000001) { printf "IMPROVED %s %s base=%s head=%s delta=%.3f\n", id, c, score[1, id, c], score[2, id, c], d; imp++ }
    }
  }
  verdict = reg > 0 ? "regression" : (imp > 0 ? "improved" : "unchanged")
  printf "verdict: %s (regressions %d, improvements %d, missing %d, tolerance %s)\n", verdict, reg, imp, miss, tol
  exit (reg > 0 || miss > 0) ? 1 : 0
}

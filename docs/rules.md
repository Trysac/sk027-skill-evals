# Rules

Every finding names the case (or criterion, or "(suite)").

| Rule | Severity | Trigger | Fix |
|---|---|---|---|
| SK027-R01 | error | two cases share an id | make ids unique |
| SK027-R02 | error | a case lists no criteria, or one not in the rubric | add the criterion to the case or the rubric |
| SK027-R03 | error | a results file mixes versions; the most common version is kept | export one version per file |
| SK027-R04 | warning | a rubric criterion has fewer than 2 anchors | write anchors for 0 and 1 at least |
| SK027-R05 | warning | no negative case in the suite | add near-miss cases that must not activate |
| SK027-R06 | error | head score is lower than base by more than the tolerance | fix the regression or justify and raise the tolerance |
| SK027-R07 | error | a case has no result, or a criterion is not scored in head | rerun the missing case |

Scores are rounded to 4 decimals before comparing, so floating-point noise never causes a finding. Verdict in compare: regression, improved (some gain beyond tolerance) or unchanged.

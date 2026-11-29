# ABLens-Go User Guide

ABLens-Go analyses an A/B experiment log. It checks the data, tests whether the treatment changed your metrics, and writes JSON, Markdown and HTML reports.

## 1. Install

Requires Go 1.24 or later. No other dependencies.

```
git clone <repository>
cd ablens-go
go build -o ablens .
```

## 2. Prepare your data

One row per user per experiment, as CSV (with a header row) or JSON Lines. The file type is chosen from the extension: `.csv`, `.jsonl`, `.json` or `.ndjson`.

| Field | Required | Rule |
|---|---|---|
| event_id | yes | unique; repeated ids are removed |
| user_id | yes | a user seen in both variants is excluded |
| variant | yes | equals `control` or `treatment` (names are configurable) |
| timestamp | yes | RFC 3339, e.g. `2026-10-01T12:30:00Z` |
| converted | yes | `0` or `1` |
| revenue | no | number, 0 or more; blank means 0 |

CSV example:

```
event_id,user_id,variant,timestamp,converted,revenue
e1,u1,control,2026-10-01T00:00:00Z,1,19.99
e2,u2,treatment,2026-10-01T00:00:01Z,0,0
```

JSON Lines example (one object per line):

```
{"event_id":"e1","user_id":"u1","variant":"control","timestamp":"2026-10-01T00:00:00Z","converted":1,"revenue":19.99}
```

## 3. Write a config

```
name: checkout-button-test
control: control
treatment: treatment
expected_split: [0.5, 0.5]
alpha: 0.05
srm_alpha: 0.001
bootstrap_iterations: 2000
workers: 4
seed: 42
metrics:
  - converted
  - revenue
```

| Key | Meaning | Default |
|---|---|---|
| name | label shown in the reports | experiment |
| control, treatment | variant names used in the log | control, treatment |
| expected_split | planned traffic share for control and treatment, must sum to 1 | [0.5, 0.5] |
| alpha | significance level and confidence interval level (0.05 gives 95%) | 0.05 |
| srm_alpha | p-value below which the traffic split is flagged as wrong | 0.001 |
| bootstrap_iterations | number of resamples, 0 turns the bootstrap off | 10000 |
| workers | goroutines used by the bootstrap | number of CPUs |
| seed | random seed, the same seed always gives the same intervals | 1 |
| metrics | `converted` (rate, z-test) and/or `revenue` (mean, Welch t-test); the first is the primary metric | converted |

`.json` configs use the same keys.

## 4. Run

```
./ablens run -data events.csv -config experiment.yaml -out report
```

Options: `-workers N`, `-iterations N` (0 disables the bootstrap), `-seed N` override the config; `-v` prints progress to stderr.

The command prints a summary and writes `report/report.json`, `report/report.md` and `report/report.html`.

Exit codes: 0 success, 1 error, 2 wrong usage, 3 the data failed the sample ratio check.

## 5. Read the report

**Verdict**

| Verdict | Meaning |
|---|---|
| SHIP | the primary metric improved and the change is statistically significant |
| DO NOT SHIP | the primary metric got significantly worse |
| INCONCLUSIVE | no significant change, or the primary metric could not be tested |
| INVALID DATA | the traffic split does not match `expected_split`; results are not trustworthy and the bootstrap is skipped |

**Data quality.** Shows how many rows were malformed, unknown-variant, duplicates, or belonged to users in both variants, and the sample ratio check. Fix the source of any large number here before trusting the result.

**Per metric.** Means per variant, absolute and relative lift, the test statistic and p-value, and two 95% intervals for the difference (treatment minus control): an analytic one from the test, and a bootstrap one from resampling. If an interval excludes 0, the change is significant at that level. The two intervals should be close; a large gap suggests skewed data and the bootstrap interval is the safer one.

## 6. Make test data

```
./ablens generate -out events.csv -rows 100000 -lift 0.01
```

| Flag | Meaning | Default |
|---|---|---|
| -rows | number of users | 100000 |
| -format | csv or jsonl | csv |
| -seed | random seed | 1 |
| -base-rate | control conversion rate | 0.10 |
| -lift | absolute conversion lift for treatment | 0.01 |
| -split | share of traffic sent to control | 0.5 |
| -mean-revenue | mean revenue per converting user (control) | 20 |
| -revenue-lift | relative revenue lift for treatment | 0.05 |
| -dup-rate | share of rows duplicated | 0 |
| -cross-rate | share of users also logged in the other variant | 0 |
| -bad-rate | share of corrupted rows added | 0 |

Try `-split 0.6` to see the INVALID DATA verdict.

## 7. Limits

- Each valid row counts as one independent observation.
- Two variants only (A/B), one comparison, no correction for multiple metrics.
- The bootstrap keeps all observations in memory and costs rows times resamples, so use fewer resamples on very large files.
- Fixed-horizon tests only; do not check results repeatedly while the experiment is still running and stop when significant.

## 8. Troubleshooting

| Message | Fix |
|---|---|
| `csv header is missing required column(s)` | add the named columns to the header |
| `no valid rows after validation` | every row failed checks; look at the malformed reasons or the variant names in your config |
| `unsupported input format` | rename the file to `.csv` or `.jsonl` |
| `unknown key` in config | check spelling against the table in section 3 |
| exit code 3 | the traffic split differs from the plan; investigate the assignment before using the results |

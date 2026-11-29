#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go build -o ablens .
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
echo "cores: $(nproc)"
echo
echo "== ingestion + validation + aggregation (bootstrap disabled) =="
for rows in 100000 250000 500000 1000000; do
  for fmt in csv jsonl; do
    ./ablens generate -out "$tmp/e.$fmt" -format "$fmt" -rows "$rows" -seed 5 -dup-rate 0.01 -cross-rate 0.005 -bad-rate 0.005 >/dev/null
    t=$(./ablens run -data "$tmp/e.$fmt" -config examples/experiment.yaml -iterations 0 -out "$tmp/o" | awk '/^Total time/{print $3}')
    printf "%-6s rows=%-8s %s\n" "$fmt" "$rows" "$t"
  done
done
echo
echo "== bootstrap scaling (200k rows, 2000 resamples, 2 metrics) =="
./ablens generate -out "$tmp/b.csv" -rows 200000 -seed 9 >/dev/null
for w in 1 2 4 8; do
  ./ablens run -data "$tmp/b.csv" -config examples/experiment.yaml -iterations 2000 -workers "$w" -out "$tmp/ob$w" >/dev/null
  s=$(python3 -c "import json;print(round(json.load(open('$tmp/ob$w/report.json'))['timings_seconds']['bootstrap'],3))")
  echo "workers=$w bootstrap_seconds=$s"
done
echo
echo "== go benchmarks =="
go test ./internal/bootstrap -run xxx -bench Workers -benchtime 10x

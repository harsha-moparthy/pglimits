#!/usr/bin/env bash
# Full study: envelopes for each workload on Postgres and its dedicated
# counterpart, then matched-rate latency runs, then the interference matrix.
# ~45 minutes end to end. Raw artifacts land in results/.
set -euo pipefail
cd "$(dirname "$0")/.."
go build -o pglimits-bin ./cmd/pglimits
BIN=./pglimits-bin

echo "=== envelopes: job queue (closed loop; latency there reflects backlog depth, throughput is the number) ==="
$BIN settle
$BIN queue --system pg    --mode twophase --producers 4 --consumers 8  --dur 45s
$BIN queue --system pg    --mode twophase --producers 8 --consumers 16 --dur 45s
$BIN queue --system pg    --mode delete   --producers 8 --consumers 16 --dur 45s
$BIN queue --system redis --producers 4 --consumers 8  --dur 45s
$BIN queue --system redis --producers 8 --consumers 16 --dur 45s

echo "=== queue latency at matched open-loop rate, 3 repeats (medians reported) ==="
for i in 1 2 3; do
  $BIN settle
  $BIN queue --system pg    --mode twophase --producers 4 --consumers 8 --rate "${QUEUE_RATE:-5000}" --dur 45s
  $BIN queue --system redis --producers 4 --consumers 8 --rate "${QUEUE_RATE:-5000}" --dur 45s
done

echo "=== envelopes: full-text search ==="
$BIN settle
for w in 4 16 32; do
  $BIN fts --system pg --workers $w --dur 30s
  $BIN fts --system es --workers $w --dur 30s
done

echo "=== envelopes: vector search ==="
$BIN settle
for ef in 40 64 128; do
  $BIN vector --system pg     --workers 16 --ef $ef --dur 30s
  $BIN vector --system qdrant --workers 16 --ef $ef --dur 30s
done

echo "=== envelopes: pub/sub fan-out (16 publishers, 10 subscribers) ==="
$BIN settle
for rate in 500 2000 5000 10000 20000; do
  $BIN pubsub --system pg    --pubs 16 --subs 10 --rate $rate --dur 20s
  $BIN pubsub --system redis --pubs 16 --subs 10 --rate $rate --dur 20s
done

echo "=== interference: search held at fixed rate, solo vs under churn, 3 repeats ==="
for i in 1 2 3; do
  $BIN mixed --target fts    --rate "${FTS_RATE:-500}"     --workers 32 --dur 45s
  $BIN mixed --target vector --rate "${VECTOR_RATE:-400}"  --workers 32 --dur 45s
  $BIN mixed --target pubsub --rate "${PUBSUB_RATE:-1000}" --dur 45s
done

$BIN report
echo "done: see RESULTS.md"

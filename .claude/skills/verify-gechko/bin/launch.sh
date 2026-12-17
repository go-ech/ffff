#!/usr/bin/env bash
# Build the harness from the current checkout and start one verification server.
# Prints the RUN_DIR and EVIDENCE_DIR to export.
set -euo pipefail

skill="$(cd "$(dirname "$0")/.." && pwd)"
repo="$(cd "$skill/../../.." && pwd)"
base="${GECHKO_VERIFY_BASE:-${TMPDIR:-/tmp}/gechko-verify}"
run_id="${RUN_ID:-$(date +%Y%m%d-%H%M%S)-$$}"
run_dir="$base/run-$run_id"
evidence_dir="$base/evidence/$run_id"

mkdir -p "$run_dir/bin" "$evidence_dir"

(cd "$skill/harness" && go build -o "$run_dir/bin/server" ./server && go build -o "$run_dir/bin/client" ./client)

git -C "$repo" rev-parse HEAD > "$run_dir/rev"
git -C "$repo" status --porcelain -- . ':!.claude' | shasum | cut -c1-12 > "$run_dir/dirty"
cp "$run_dir/rev" "$evidence_dir/rev"

nohup "$run_dir/bin/server" -dir "$run_dir" > "$run_dir/server.log" 2>&1 &
echo $! > "$run_dir/pid"

for _ in $(seq 1 50); do
	if grep -q '^ready ' "$run_dir/server.log" 2>/dev/null; then
		echo "RUN_DIR=$run_dir"
		echo "EVIDENCE_DIR=$evidence_dir"
		exit 0
	fi
	if ! kill -0 "$(cat "$run_dir/pid")" 2>/dev/null; then
		echo "server exited:" >&2
		cat "$run_dir/server.log" >&2
		exit 1
	fi
	sleep 0.2
done

echo "server not ready after 10s" >&2
exit 1

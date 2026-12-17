#!/usr/bin/env bash
# Stop the server this run started and remove the run directory. Evidence is kept.
set -uo pipefail

run_dir="${1:?usage: cleanup.sh RUN_DIR EVIDENCE_DIR}"
evidence_dir="${2:?usage: cleanup.sh RUN_DIR EVIDENCE_DIR}"

if [ -f "$run_dir/pid" ]; then
	pid="$(cat "$run_dir/pid")"
	if ps -p "$pid" -o command= 2>/dev/null | grep -q "$run_dir/bin/server"; then
		kill "$pid" && echo "stopped $pid"
	fi
fi

[ -f "$run_dir/server.log" ] && cp "$run_dir/server.log" "$evidence_dir/server.log"
rm -rf "$run_dir"
echo "evidence kept in $evidence_dir"
ls "$evidence_dir"

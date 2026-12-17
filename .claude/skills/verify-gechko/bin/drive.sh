#!/usr/bin/env bash
# Run one client command against the instance and record it as evidence.
# usage: drive.sh RUN_DIR EVIDENCE_DIR LABEL connect|inspect -config NAME [-name HOST]
set -uo pipefail

run_dir="${1:?RUN_DIR}"; evidence_dir="${2:?EVIDENCE_DIR}"; label="${3:?LABEL}"; shift 3
out="$evidence_dir/$label.txt"

{
	echo "\$ client $* -dir $run_dir"
	stdout="$("$run_dir/bin/client" "$1" -dir "$run_dir" "${@:2}" 2>"$evidence_dir/.stderr")"
	code=$?
	echo "--- stdout"; echo "$stdout"
	echo "--- stderr"; cat "$evidence_dir/.stderr"
	echo "--- exit $code"
} > "$out"
rm -f "$evidence_dir/.stderr"

cat "$out"
grep -q '^--- exit 0$' "$out"

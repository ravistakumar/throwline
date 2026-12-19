#!/usr/bin/env bash
# throwline demo: what a coding agent sees when its shell command fails.
#
# Run from anywhere inside the throwline checkout:
#
#     bash examples/demo/run.sh      (or: make demo)
#
# Needs Go and git. It builds throwline from this checkout (or uses $THROWLINE if set), works in a
# temporary directory, and deletes it at the end unless KEEP=1. Nothing outside that directory is
# touched. The output must stay the same as transcript.txt on macOS and Linux; scripts/demo-check.sh
# checks that, so run it after any change here and copy the new output into transcript.txt.
#
# Step 1 replays error texts recorded on macOS, so that it prints the same everywhere. Every other
# step runs live.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/throwline-demo.XXXXXX")
if [[ "${KEEP:-}" == 1 ]]; then
	trap 'echo; echo "Demo directory kept at: $work"' EXIT
else
	trap 'rm -rf "$work"' EXIT
fi

if [[ -t 1 ]]; then
	say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
else
	say() { printf '\n%s\n' "$*"; }
fi
note() { printf '%s\n' "$*"; }
show() { printf '\n$ %s\n' "$*"; }

# Plain, untranslated messages; no personal git settings; git looks for a repository only inside
# the demo directory; no extra rows from the caller.
export LC_ALL=C LANG=C
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_CEILING_DIRECTORIES="$(dirname "$work")"
export GOTOOLCHAIN=local GOFLAGS=
export GOCACHE="${GOCACHE:-${TMPDIR:-/tmp}/gocache}"
unset THROWLINE_ROWS

if [[ -n "${THROWLINE:-}" ]]; then
	tl=$THROWLINE
else
	say "Building throwline from this checkout"
	(cd "$root" && go build -trimpath -o "$work/bin/throwline" ./cmd/throwline)
	tl="$work/bin/throwline"
fi
throwline() { "$tl" "$@"; }

# json_string: stdin as one JSON string. Escapes backslashes, double quotes and tabs; joins lines
# with \n.
tab=$(printf '\t')
json_string() {
	sed -e 's/\\/\\\\/g' -e 's/"/\\"/g' -e "s/$tab/\\\\t/g" |
		awk 'BEGIN { printf "\"" } NR > 1 { printf "\\n" } { printf "%s", $0 } END { printf "\"" }'
}

# claude_payload CMD EXIT OUTPUT-FILE: the fields of Claude Code's PostToolUseFailure payload that
# throwline reads. Claude Code puts "Exit code N", then the output, in "error".
claude_payload() {
	printf '{\n  "hook_event_name": "PostToolUseFailure",\n  "tool_name": "Bash",\n'
	printf '  "tool_input": {"command": %s},\n' "$(printf '%s' "$1" | json_string)"
	printf '  "error": %s\n}\n' "$({ printf 'Exit code %s\n' "$2"; cat "$3"; } | json_string)"
}

# A small Go project in its own git repository. The agent starts one folder above it.
mkdir -p "$work/app"
cd "$work"
cat >app/go.mod <<'EOF'
module example.com/app

go 1.21
EOF
cat >app/calc.go <<'EOF'
package calc

// Add returns the sum of a and b.
func Add(a, b int) int { return a + b + 1 }
EOF
cat >app/calc_test.go <<'EOF'
package calc

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(2, 2); got != 4 {
		t.Errorf("Add(2, 2) = %d, want 4", got)
	}
}
EOF
git init -q -b main app

say "Step 1: a GNU habit on macOS (replayed)"
note "This step replays error texts recorded from macOS's own sed and date (macOS 27.2),"
note "so it shows the same on every system. --os darwin tells throwline where they ran."
note "On a Mac, the commands fail this way live."

sed_cmd="sed -i 's/a/b/' config.txt"
cat >sed-output.txt <<'EOF'
sed: 1: "config.txt
": command c expects \ followed by text
EOF
show "$sed_cmd"
cat sed-output.txt
note "(exit 1, recorded on macOS)"
show "throwline why --os darwin --cmd \"$sed_cmd\" --exit 1 < sed-output.txt"
throwline why --os darwin --cmd "$sed_cmd" --exit 1 <sed-output.txt

date_cmd="date -d yesterday +%Y-%m-%d"
cat >date-output.txt <<'EOF'
date: illegal option -- d
usage: date [-jnRu] [-I[date|hours|minutes|seconds|ns]] [-f input_fmt]
            [ -z output_zone ] [-r filename|seconds] [-v[+|-]val[y|m|w|d|H|M|S]]
            [[[[mm]dd]HH]MM[[cc]yy][.SS] | new_date] [+output_fmt]
EOF
show "$date_cmd"
cat date-output.txt
note "(exit 1, recorded on macOS)"
show "throwline why --os darwin --cmd '$date_cmd' --exit 1 < date-output.txt"
throwline why --os darwin --cmd "$date_cmd" --exit 1 <date-output.txt

note
note "GNU sed on Linux accepts sed -i without a suffix, so that row is for macOS only:"
show "throwline why --os linux --cmd \"$sed_cmd\" --exit 1 < sed-output.txt"
set +e
throwline why --os linux --cmd "$sed_cmd" --exit 1 <sed-output.txt
code=$?
set -e
note "(exit $code: no hint, nothing printed)"

say "Step 2: a failure, run live"
note "The agent is one folder above the repository and runs git status:"
show "git status"
set +e
git status >git-output.txt 2>&1
git_code=$?
set -e
cat git-output.txt
note "(exit $git_code)"
show "throwline why --cmd 'git status' --exit $git_code < git-output.txt"
throwline why --cmd "git status" --exit "$git_code" <git-output.txt

say "Step 3: the same failure through the Claude Code hook (live)"
note "Claude Code runs throwline hook claude after a Bash command fails and sends a"
note "payload on stdin. These are the fields throwline reads; Claude Code sends a few more."
claude_payload "git status" "$git_code" git-output.txt >payload.json
show "cat payload.json"
cat payload.json
show "throwline hook claude < payload.json"
throwline hook claude <payload.json
note "(exit $?)"
note "Claude Code puts additionalContext next to the failed command's output, so the"
note "agent reads the hint before its next step."

say "Step 4: the fixed command works (live)"
note "The agent follows the hint:"
show "git -C app status --short"
git -C app status --short
note "(exit $?)"

say "Step 5: no hint unless a row is sure (live)"
note "A test fails. No row is sure what is wrong, so throwline stays silent."
note "(Test timings are left out of the output below.)"
show "cd app && go test ./..."
set +e
(cd app && go test ./...) >test-output.txt 2>&1
test_code=$?
set -e
sed -E -e 's/ \([0-9.]+s\)$//' -e "s/$tab[0-9.]+s\$//" test-output.txt
note "(exit $test_code)"
show "throwline why --cmd 'go test ./...' --exit $test_code < test-output.txt"
set +e
throwline why --cmd "go test ./..." --exit "$test_code" <test-output.txt
code=$?
set -e
note "(exit $code: no hint, nothing printed)"

claude_payload "go test ./..." "$test_code" test-output.txt >payload.json
show "throwline hook claude < payload.json"
throwline hook claude <payload.json
note "(exit $?: no reply, and the agent goes on as before)"
show "echo 'not a payload' | throwline hook claude"
echo 'not a payload' | throwline hook claude
note "(exit $?: a hook never blocks or breaks the agent)"

say "What happened"
note "- Each hint is one line: what to write first, then why, then the row's ID."
note "  throwline show ID prints the row and the scripts it was tested with."
note "- The hook's reply is the same hint, in the shape Claude Code reads."
note "- A failure that no row is sure about gets nothing, and a hook always exits 0."

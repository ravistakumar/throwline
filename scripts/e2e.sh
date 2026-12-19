#!/bin/sh
# End-to-end check of throwline as an agent or a person uses it: a freshly built binary, real
# failing commands in a temporary folder, and the hint read back from `throwline why` and from
# `throwline hook plain`. CI runs it on Linux and macOS (`sh scripts/e2e.sh`).
#
#   1. sed -i on macOS (BSD sed), or on Linux (GNU sed takes it: no hint)
#   2. git checkout -b with a branch that exists
#   3. [[ ]] run by dash
#   4. no hint: exit status 0, an unrelated error, empty input, a broken payload, an unknown agent
#   5. why, hook and setup write no files; every hook adapter exits 0 on an empty payload
#   6. extra rows load from THROWLINE_ROWS only, never from the working folder
#
# Each hint must be the same line from why and from hook plain. The script stops at the first
# check that fails and says why. It writes only under a temporary folder, which it removes.
set -eu

fail() {
	echo "e2e: FAIL: $*" >&2
	exit 1
}
step() { printf '\n== %s ==\n' "$*"; }

root=$(cd "$(dirname "$0")/.." && pwd -P)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/throwline-e2e.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' INT TERM

step "build"
(cd "$root" && GOCACHE="${GOCACHE:-${TMPDIR:-/tmp}/gocache}" GOTOOLCHAIN="${GOTOOLCHAIN:-local}" \
	go build -o "$tmp/bin/throwline" ./cmd/throwline)
PATH="$tmp/bin:$PATH"
export PATH
throwline version

# Plain, untranslated tool messages; no personal git settings; no extra rows from the caller.
LC_ALL=C
LANG=C
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
export LC_ALL LANG GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM
unset THROWLINE_ROWS

case $(uname -s) in
Darwin) system=darwin ;;
Linux) system=linux ;;
*) fail "run this on macOS or Linux; throwline has rows for no other system" ;;
esac

work="$tmp/work"
mkdir "$work"

# try CMD: run CMD with sh in the working folder. Sets cmd, out (stdout and stderr together) and rc.
try() {
	cmd=$1
	set +e
	out=$(cd "$work" && sh -c "$cmd" 2>&1)
	rc=$?
	set -e
	printf '$ %s\n%s\n(exit %s)\n' "$cmd" "$out" "$rc"
}

# json_string: stdin as one JSON string. Escapes backslashes, double quotes and tabs; joins lines with \n.
tab=$(printf '\t')
json_string() {
	sed -e 's/\\/\\\\/g' -e 's/"/\\"/g' -e "s/$tab/\\\\t/g" |
		awk 'BEGIN { printf "\"" } NR > 1 { printf "\\n" } { printf "%s", $0 } END { printf "\""; }'
}

# payload [EXIT]: the plain hook's JSON for the last try; EXIT overrides its status.
payload() {
	printf '{"command": %s, "output": %s, "exit": %s}' \
		"$(printf '%s' "$cmd" | json_string)" "$(printf '%s\n' "$out" | json_string)" "${1:-$rc}"
}

# have_row ID: the row must still be in the table this script was written against.
have_row() {
	throwline show "$1" >/dev/null 2>&1 ||
		fail "the row $1 is not in the table any more; pick another row for this step in scripts/e2e.sh"
}

# expect_hint ID [WHY FLAGS...]: the last try must draw row ID's hint, the same line from
# throwline why and from throwline hook plain.
expect_hint() {
	id=$1
	shift
	set +e
	got=$(printf '%s\n' "$out" | throwline why --cmd "$cmd" --exit "$rc" "$@" 2>"$tmp/err")
	why_rc=$?
	set -e
	[ "$why_rc" = 0 ] || fail "throwline why exited $why_rc, want 0 (a hint) for: $cmd ($(cat "$tmp/err"))"
	[ ! -s "$tmp/err" ] || fail "throwline why wrote to stderr: $(cat "$tmp/err")"
	case $got in
	"hint: write: "*" | cause: "*" [throwline $id]") ;;
	*) fail "throwline why chose the wrong hint for: $cmd; got: $got" ;;
	esac
	[ "$(printf '%s\n' "$got" | wc -l | tr -d ' ')" = 1 ] || fail "throwline why printed more than one line: $got"
	[ ${#got} -le 200 ] || fail "the hint is ${#got} bytes; the limit is 200: $got"
	if [ $# -eq 0 ]; then
		set +e
		hooked=$(payload | throwline hook plain 2>"$tmp/err")
		hook_rc=$?
		set -e
		[ "$hook_rc" = 0 ] || fail "throwline hook plain exited $hook_rc, want 0"
		[ ! -s "$tmp/err" ] || fail "throwline hook plain wrote to stderr: $(cat "$tmp/err")"
		[ "$hooked" = "$got" ] || fail "hook plain and why disagree for: $cmd; hook: $hooked; why: $got"
	fi
	printf 'hint: ok (%s)\n%s\n' "$id" "$got"
}

# expect_no_hint [WHY FLAGS...]: the last try must draw no hint: why exits 1 and prints nothing,
# and hook plain exits 0 and prints nothing.
expect_no_hint() {
	set +e
	got=$(printf '%s\n' "$out" | throwline why --cmd "$cmd" "$@" 2>"$tmp/err")
	why_rc=$?
	set -e
	[ "$why_rc" = 1 ] || fail "throwline why exited $why_rc, want 1 (no hint) for: $cmd; it printed: $got"
	[ -z "$got" ] || fail "throwline why printed something with no hint: $got"
	[ ! -s "$tmp/err" ] || fail "throwline why wrote to stderr: $(cat "$tmp/err")"
	set +e
	hooked=$(payload | throwline hook plain 2>"$tmp/err")
	hook_rc=$?
	set -e
	[ "$hook_rc" = 0 ] || fail "throwline hook plain exited $hook_rc, want 0"
	[ -z "$hooked" ] || fail "throwline hook plain printed something with no hint: $hooked"
	[ ! -s "$tmp/err" ] || fail "throwline hook plain wrote to stderr: $(cat "$tmp/err")"
	echo "no hint: ok"
}

step "1. sed -i"
have_row sed-inplace-suffix
printf 'a\n' >"$work/f.txt"
try "sed -i 's/a/b/' f.txt"
if [ "$system" = darwin ]; then
	[ "$rc" != 0 ] || fail "BSD sed took -i without a suffix; is GNU sed first on PATH? $(command -v sed)"
	sed_out=$out
	expect_hint sed-inplace-suffix
	try "sed -i '' 's/a/b/' f.txt"
	[ "$rc" = 0 ] || fail "the hint's own command failed"
	expect_no_hint --exit 0
else
	[ "$rc" = 0 ] || fail "GNU sed should take sed -i without a suffix"
	expect_no_hint --exit 0
	# The text BSD sed prints, as a macOS machine would send it.
	cmd="sed -i 's/a/b/' f.txt"
	out=$(printf 'sed: 1: "f.txt\n": invalid command code f')
	rc=1
	expect_hint sed-inplace-suffix --os darwin
	expect_no_hint --exit 1 --os linux
	sed_out=$out
fi
# The same failing text with exit status 0 draws no hint (only on failure).
cmd="sed -i 's/a/b/' f.txt"
out=$sed_out
rc=0
expect_no_hint --exit 0 --os darwin

step "2. git checkout -b with a branch that exists"
have_row git-branch-exists
mkdir "$work/repo"
(cd "$work/repo" && git init -q -b main &&
	git -c user.name=e2e -c user.email=e2e commit -q --allow-empty -m first && git branch feature) ||
	fail "could not make a git repository (git 2.28 or later is needed for init -b)"
work="$work/repo"
try "git checkout -b feature"
[ "$rc" != 0 ] || fail "git checkout -b with an existing branch exited 0"
expect_hint git-branch-exists
# With the exit status unknown, the hint still comes.
set +e
printf '%s\n' "$out" | throwline why --cmd "$cmd" >/dev/null
why_rc=$?
set -e
[ "$why_rc" = 0 ] || fail "throwline why gave no hint when --exit was left out"
try "git switch feature"
[ "$rc" = 0 ] || fail "the hint's own command failed"
expect_no_hint --exit 0
work="$tmp/work"

step "3. [[ ]] run by dash"
have_row sh-double-bracket
command -v dash >/dev/null 2>&1 || fail "install dash (it is /bin/sh on Debian and Ubuntu, and /bin/dash on macOS)"
try "dash -c 'a=1; [[ \$a = 1 ]]'"
[ "$rc" != 0 ] || fail "dash took [[ ]]"
expect_hint sh-double-bracket
try "dash -c 'a=1; [ \"\$a\" = 1 ]'"
[ "$rc" = 0 ] || fail "the hint's own command failed"
expect_no_hint --exit 0

step "4. no hint"
try "ls nosuch.txt"
[ "$rc" != 0 ] || fail "ls of a missing file exited 0"
expect_no_hint --exit "$rc"
set +e
got=$(throwline why --exit 1 </dev/null 2>&1)
why_rc=$?
set -e
[ "$why_rc" = 1 ] && [ -z "$got" ] || fail "empty input: why exited $why_rc and printed: $got"
echo "empty input: ok"
set +e
got=$(printf '{"command": "sed -i' | throwline hook plain 2>&1)
hook_rc=$?
set -e
[ "$hook_rc" = 0 ] && [ -z "$got" ] || fail "broken payload: hook exited $hook_rc and printed: $got"
echo "broken payload: ok"
set +e
got=$(throwline hook nosuchagent </dev/null 2>"$tmp/err")
hook_rc=$?
set -e
[ "$hook_rc" = 0 ] && [ -z "$got" ] || fail "unknown agent: hook exited $hook_rc and printed: $got"
[ "$(wc -l <"$tmp/err" | tr -d ' ')" = 1 ] || fail "unknown agent: want one line on stderr, got: $(cat "$tmp/err")"
echo "unknown agent: ok ($(cat "$tmp/err"))"
set +e
throwline why --exit one </dev/null >/dev/null 2>&1
why_rc=$?
set -e
[ "$why_rc" = 2 ] || fail "why --exit one exited $why_rc, want 2 (usage)"
echo "usage error: ok"

step "5. nothing written; every adapter exits 0"
quiet="$tmp/quiet"
mkdir "$quiet"
cd "$quiet"
printf 'sed: 1: "f.txt\n": invalid command code f\n' | throwline why --os darwin --cmd "sed -i 's/a/b/' f.txt" --exit 1 >/dev/null
printf '{"command": "sed -i x f", "output": "invalid command code f", "exit": 1}' | throwline hook plain >/dev/null
set +e
names=$(throwline setup 2>&1 >/dev/null)
set -e
names=${names#*name one agent: }
[ -n "$names" ] && [ "${names#throwline}" = "$names" ] || fail "throwline setup did not list the agents: $names"
for name in $(printf '%s\n' "$names" | tr -d ','); do
	throwline setup "$name" >"$tmp/setup.out" || fail "throwline setup $name exited non-zero"
	grep -q . "$tmp/setup.out" || fail "throwline setup $name printed nothing"
	set +e
	got=$(throwline hook "$name" </dev/null 2>&1)
	hook_rc=$?
	set -e
	[ "$hook_rc" = 0 ] && [ -z "$got" ] || fail "hook $name with an empty payload exited $hook_rc and printed: $got"
	echo "setup and hook: ok ($name)"
done
cd "$tmp"
[ -z "$(ls -A "$quiet")" ] || fail "why, hook or setup wrote files: $(ls -A "$quiet")"
echo "no files written: ok"

step "6. extra rows: only from THROWLINE_ROWS"
rows="$tmp/rows"
mkdir "$rows"
cat >"$rows/e2e.hints" <<'EOF'
# A row for this script only.
== e2e-notes-missing
tool: cat
os: any
seen: No such file or directory
cmd-re: \bcat\s+notes\.txt
cause: notes.txt is made by the setup step, which has not run in this folder.
write: printf 'x\n' > notes.txt, then cat notes.txt
fails:
    cat notes.txt
works:
    printf 'x\n' > notes.txt
    cat notes.txt
EOF
throwline lint "$rows" || fail "the extra row does not pass lint"
(cd "$tmp" && throwline replay "$rows") || fail "the extra row does not replay"
try "cat notes.txt"
[ "$rc" != 0 ] || fail "cat of a missing file exited 0"
expect_no_hint --exit "$rc"
THROWLINE_ROWS=$rows
export THROWLINE_ROWS
expect_hint e2e-notes-missing
# Rows in the working folder are never read, whatever their place.
unset THROWLINE_ROWS
mkdir "$work/hints"
cp "$rows/e2e.hints" "$work/e2e.hints"
cp "$rows/e2e.hints" "$work/hints/e2e.hints"
(cd "$work" && printf '%s\n' "$out" | throwline why --cmd "$cmd" --exit "$rc" >/dev/null) &&
	fail "rows in the working folder were read"
echo "rows in the working folder: not read: ok"
# An extra file with a problem is left out, with one line on stderr; the other rows still work.
mkdir "$tmp/broken"
printf '== Bad ID\ntool: cat\n' >"$tmp/broken/bad.hints"
THROWLINE_ROWS="$tmp/broken:$rows"
export THROWLINE_ROWS
set +e
got=$(printf '%s\n' "$out" | throwline why --cmd "$cmd" --exit "$rc" 2>"$tmp/err")
why_rc=$?
set -e
[ "$why_rc" = 0 ] || fail "a broken extra file stopped the good one; why exited $why_rc"
[ "$(wc -l <"$tmp/err" | tr -d ' ')" = 1 ] || fail "want one line on stderr for the broken file, got: $(cat "$tmp/err")"
echo "broken extra file: left out: ok ($(cat "$tmp/err"))"
unset THROWLINE_ROWS

printf '\ne2e: all checks passed\n'

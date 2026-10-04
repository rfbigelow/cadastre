#!/usr/bin/env bash
# PreToolUse hook: while a fix task holds the test lock, block edits to test
# files so the agent cannot weaken the check it is trying to satisfy.
#
# Lock on:  touch .claude/state/tests-locked   (after committing the failing test)
# Lock off: rm .claude/state/tests-locked      (after the fix is verified)
#
# Exit 0 = allow, exit 2 = block (stderr is shown to Claude).

set -euo pipefail
LOCK="${CLAUDE_PROJECT_DIR:-.}/.claude/state/tests-locked"
[[ -f "$LOCK" ]] || exit 0

input="$(cat)"
tool="$(jq -r '.tool_name // empty' <<<"$input")"

# Adjust to your stacks: Go, Python, C#/Unity, JS/TS.
TEST_RE='(_test\.go$|(^|/)test_[^/]*\.py$|_test\.py$|(^|/)Tests?/|Tests?\.cs$|\.(test|spec)\.[jt]sx?$|(^|/)__tests__/)'

block() {
  echo "Blocked: test files are locked for this fix task ($1)." >&2
  echo "Fix the code so the existing test passes. If the test itself is wrong, stop and report to the orchestrator." >&2
  exit 2
}

case "$tool" in
  Edit|Write|MultiEdit|NotebookEdit)
    path="$(jq -r '.tool_input.file_path // .tool_input.notebook_path // empty' <<<"$input")"
    if [[ "$path" =~ $TEST_RE ]]; then block "$path"; fi
    ;;
  Bash)
    # Best effort: catch obvious shell writes to test files (sed -i, redirects,
    # tee, rm, mv, git checkout/restore). Not airtight; the verifier's
    # git diff check is the backstop.
    cmd="$(jq -r '.tool_input.command // empty' <<<"$input")"
    if [[ "$cmd" =~ (sed[[:space:]]+-i|\>|tee|rm[[:space:]]|mv[[:space:]]|git[[:space:]]+(checkout|restore)) ]] \
       && tr ' ' '\n' <<<"$cmd" | grep -Eq "$TEST_RE"; then
      block "$cmd"
    fi
    ;;
esac
exit 0

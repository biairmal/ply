# Claude Code runs this when it is about to stop. Exit code 2 sends it back to work with the output below.
cd "$CLAUDE_PROJECT_DIR" || exit 1

# Skip when nothing changed since the last pass: same commit, same edits, same new files.
state=$({
  git rev-parse HEAD
  git diff HEAD
  git ls-files --others --exclude-standard
  git ls-files --others --exclude-standard | git hash-object --stdin-paths
} 2>/dev/null | git hash-object --stdin)
passed=.ply/tmp/verified
[ "$state" = "$(cat "$passed" 2>/dev/null)" ] && exit 0

if ! command -v mise >/dev/null; then
  echo "ply: mise is not on PATH, so task verify:fast did not run." >&2
  exit 1 # shown to the person, and Claude stops as usual
fi

if ! output=$(mise x -- task verify:fast 2>&1); then
  printf 'task verify:fast failed. The end of its output:\n%s\n' "$(printf '%s\n' "$output" | tail -n 40)" >&2
  exit 2
fi
mkdir -p .ply/tmp && echo "$state" >"$passed"

# Claude Code runs this when it is about to stop. Exit code 2 sends it back to work with the output below.
cd "$CLAUDE_PROJECT_DIR" || exit 1

# Without uncommitted changes there is nothing new to check.
[ -n "$(git status --porcelain)" ] || exit 0

if ! command -v mise >/dev/null; then
  echo "ply: mise is not on PATH, so task verify did not run." >&2
  exit 1 # shown to the person, and Claude stops as usual
fi

if ! output=$(mise x -- task verify 2>&1); then
  printf 'task verify failed. The end of its output:\n%s\n' "$(printf '%s\n' "$output" | tail -n 40)" >&2
  exit 2
fi

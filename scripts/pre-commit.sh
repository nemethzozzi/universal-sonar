#!/usr/bin/env sh
set -eu

REPO_ROOT=$(git rev-parse --show-toplevel)
cd "$REPO_ROOT"

STAGED=$(git diff --cached --name-only --diff-filter=ACM)
if [ -z "$STAGED" ]; then
  exit 0
fi

# 1. Prettier check on staged files (blocks commit on formatting errors)
PRETTIER_CMD=""
if command -v prettier >/dev/null 2>&1; then
  PRETTIER_CMD="prettier"
elif command -v npx >/dev/null 2>&1; then
  PRETTIER_CMD="npx --yes prettier@3"
else
  echo "pre-commit error: neither prettier nor npx found in PATH" >&2
  exit 1
fi

IGNORE_ARGS=""
if [ -f .gitignore ]; then
  IGNORE_ARGS="$IGNORE_ARGS --ignore-path .gitignore"
fi
if [ -f .prettierignore ]; then
  IGNORE_ARGS="$IGNORE_ARGS --ignore-path .prettierignore"
fi

# shellcheck disable=SC2086
if ! git diff --cached --name-only --diff-filter=ACM -z | xargs -0 $PRETTIER_CMD --check --ignore-unknown --no-error-on-unmatched-pattern $IGNORE_ARGS; then
  echo "" >&2
  echo "Commit aborted: Prettier found formatting issues. Run 'make prettier-write' and re-stage." >&2
  exit 1
fi

# 2. gofmt check on staged Go files
STAGED_GO=$(git diff --cached --name-only --diff-filter=ACM -- '*.go')
if [ -n "$STAGED_GO" ]; then
  UNFORMATTED=""
  if command -v gofmt >/dev/null 2>&1; then
    UNFORMATTED=$(git diff --cached --name-only --diff-filter=ACM -z -- '*.go' | xargs -0 gofmt -l)
  elif command -v docker >/dev/null 2>&1 && docker image inspect golang:1.23-alpine >/dev/null 2>&1; then
    UNFORMATTED=$(git diff --cached --name-only --diff-filter=ACM -z -- '*.go' | xargs -0 docker run --rm -v "$PWD:/src" -w /src golang:1.23-alpine gofmt -l)
  fi
  if [ -n "$UNFORMATTED" ]; then
    echo "Commit aborted: unformatted Go files:" >&2
    echo "$UNFORMATTED" >&2
    exit 1
  fi
fi


#!/usr/bin/env bash
set -euo pipefail

pattern='(^|[[:space:]])//[[:space:]]*nolint([:]|[[:space:]]|$)'
if matches=$(git grep --untracked -n -I -E "$pattern" -- '*.go'); then
	printf 'Disallowed nolint directives found:\n%s\n' "$matches" >&2
	exit 1
else
	status=$?
	if [ "$status" -ne 1 ]; then
		exit "$status"
	fi
fi

printf 'No nolint directives found.\n'
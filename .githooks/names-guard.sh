#!/usr/bin/env bash
# names-guard: refuse text that holds a private name. The list lives
# outside the repository, one term per line, in
# ${NAMES_GUARD_TERMS:-$HOME/.config/names-guard/terms.txt}; nothing derived
# from it is stored here. Terms match as whole words, case-insensitive.
# With no list on this machine the guard says so and passes.
#
#   names-guard.sh < text      exit 1 and name the matching lines on a hit
set -euo pipefail
terms=${NAMES_GUARD_TERMS:-$HOME/.config/names-guard/terms.txt}
if [ ! -r "$terms" ]; then
	echo "names-guard: no term list at $terms; skipped" >&2
	exit 0
fi
hits=$(grep -n -i -w -F -f <(grep -v -e '^[[:space:]]*$' -e '^#' "$terms") || true)
if [ -n "$hits" ]; then
	echo "names-guard: a private name is in the text below (line numbers of the checked text):" >&2
	echo "$hits" | cut -d: -f1 | sed 's/^/  line /' >&2
	exit 1
fi

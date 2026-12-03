#!/usr/bin/env bash
# names-guard: refuse text that holds a private name. The list lives
# outside the repository, one term per line, in
# ${NAMES_GUARD_TERMS:-$HOME/.config/names-guard/terms.txt}; nothing derived
# from it is stored here. Terms match as whole words, case-insensitive.
# With no list on this machine the guard says so and passes. Lines that
# match a pattern in ${NAMES_GUARD_ALLOW:-$HOME/.config/names-guard/allow.txt}
# are not reported.
#
#   names-guard.sh < text      exit 1 and name the matching lines on a hit
set -euo pipefail
terms=${NAMES_GUARD_TERMS:-$HOME/.config/names-guard/terms.txt}
if [ ! -r "$terms" ]; then
	echo "names-guard: no term list at $terms; skipped" >&2
	exit 0
fi
allow=${NAMES_GUARD_ALLOW:-$HOME/.config/names-guard/allow.txt}
hits=$(grep -n -i -w -F -f <(grep -v -e '^[[:space:]]*$' -e '^#' "$terms") || true)
# A hit line that matches an allow pattern (extended regex, one per line,
# kept beside the term list, never in the repository) is code that spells
# a term by accident, such as a language keyword, and is not a name.
if [ -n "$hits" ] && [ -r "$allow" ]; then
	pats=$(grep -v -e '^[[:space:]]*$' -e '^#' "$allow" || true)
	if [ -n "$pats" ]; then
		hits=$(printf '%s\n' "$hits" | while IFS= read -r h; do
			printf '%s\n' "${h#*:}" | grep -q -i -E -f <(printf '%s\n' "$pats") || printf '%s\n' "$h"
		done)
	fi
fi
if [ -n "$hits" ]; then
	echo "names-guard: a private name is in the text below (line numbers of the checked text):" >&2
	echo "$hits" | cut -d: -f1 | sed 's/^/  line /' >&2
	exit 1
fi

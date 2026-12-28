#!/bin/sh
# Prints the projects in ./projects that changed between a commit and HEAD, one name a line.
#
#   .github/affected.sh <base commit>
#
# With no base, or one git cannot diff against, it prints every project: deploying too much is safe.
set -eu
# No globbing: a path like secrets/*.go goes to git as written.
set -f
cd "$(dirname "$0")/.."
base=${1:-}

grep -v -e '^#' -e '^$' .github/projects | while read -r name paths; do
	# $paths is unquoted so each path is its own argument.
	if [ -z "$base" ] || ! git diff --quiet "$base" HEAD -- $paths; then
		echo "$name"
	fi
done

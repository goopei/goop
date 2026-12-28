#!/bin/sh
# Builds and publishes every E2B template in ../../templates. A template is a
# directory holding an e2b.Dockerfile, and is published under the directory's name,
# with the extra `e2b template create` options its e2b.args file holds, if it has one.
# Runs in the image built from the Dockerfile beside it, with E2B_API_KEY set.
# TODO: run this from CI when templates/ changes; today it is run by hand, and a template edit does
# nothing until someone does.
set -eu
: "${E2B_API_KEY:?E2B_API_KEY must be set}"
cd "$(dirname "$0")/../../templates"

for dockerfile in */e2b.Dockerfile; do
	name=${dockerfile%/e2b.Dockerfile}
	echo "publishing template $name"
	args=
	[ -f "$name/e2b.args" ] && args=$(cat "$name/e2b.args")
	eval "set -- $args"
	e2b template create "$name" --path "$name" "$@"
done

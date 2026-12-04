#!/bin/sh

set -eu

: "${RELEASE_TAG:?missing release tag}"
: "${GITHUB_REF:?missing workflow ref}"
: "${GITHUB_SHA:?missing workflow commit}"
: "${GITHUB_OUTPUT:?missing workflow output}"

case "$RELEASE_TAG" in
	v*) ;;
	*)
		echo "Release tag must begin with v." >&2
		exit 1
		;;
esac
git check-ref-format "refs/tags/$RELEASE_TAG"

if [ "$GITHUB_REF" != refs/heads/main ]; then
	echo "Prepare release must run from main." >&2
	exit 1
fi

git fetch --no-tags origin refs/heads/main
commit=$(git rev-parse --verify 'FETCH_HEAD^{commit}')
if [ "$commit" != "$GITHUB_SHA" ]; then
	echo "Main changed after the workflow started; start a new run." >&2
	exit 1
fi
printf 'commit=%s\n' "$commit" >> "$GITHUB_OUTPUT"

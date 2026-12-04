#!/bin/sh

set -eu

: "${RELEASE_TAG:?missing release tag}"
: "${EXPECTED_COMMIT:?missing validated commit}"
: "${GITHUB_RUN_ID:?missing workflow run ID}"

case "$GITHUB_RUN_ID" in
	*[!0-9]*)
		echo "Invalid workflow run ID." >&2
		exit 1
		;;
esac

ref="refs/tags/$RELEASE_TAG"
git check-ref-format "$ref"
message="Prepared by GitHub Actions run $GITHUB_RUN_ID"

if git ls-remote --exit-code --refs origin "$ref" > /dev/null; then
	git fetch --no-tags origin "$ref:$ref"
	if [ "$(git cat-file -t "$ref")" != tag ] \
		|| [ "$(git rev-parse --verify "$ref^{commit}")" != "$EXPECTED_COMMIT" ] \
		|| [ "$(git cat-file tag "$ref" | tail -n 1)" != "$message" ]; then
		echo "Release tag already exists and does not belong to this run and commit." >&2
		exit 1
	fi
	echo "Resuming release using the tag created by this run."
	exit 0
else
	status=$?
	if [ "$status" -ne 2 ]; then
		echo "Could not check the remote release tag." >&2
		exit "$status"
	fi
fi

git fetch --no-tags origin refs/heads/main
if [ "$(git rev-parse --verify 'FETCH_HEAD^{commit}')" != "$EXPECTED_COMMIT" ]; then
	echo "Main changed after validation; start a new run." >&2
	exit 1
fi

git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' \
	-c tag.gpgSign=false tag -a "$RELEASE_TAG" -m "$message" "$EXPECTED_COMMIT"
git push origin "$ref:$ref"

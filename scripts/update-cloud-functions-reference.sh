#!/usr/bin/env bash
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
submodule="${root}/Infrastructure/cloud-functions"
branch="${CLOUD_FUNCTIONS_BRANCH:-agent/toolhive-platform-governance}"

if [[ -n "$(git -C "${root}" status --porcelain --untracked-files=no)" ]]; then
  echo "Refusing to update from a dirty Network Decomplexer worktree." >&2
  exit 1
fi

git -C "${root}" -c submodule.Infrastructure/cloud-functions.update=checkout \
  submodule update --init Infrastructure/cloud-functions
git -C "${submodule}" fetch origin "${branch}"
git -C "${submodule}" checkout --detach FETCH_HEAD

echo "cloud-functions now points to $(git -C "${submodule}" rev-parse HEAD)"
echo "Review the infrastructure diff and commit the submodule pointer explicitly."

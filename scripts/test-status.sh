#!/usr/bin/env bash
# Real disposable repositories; no network or user Git configuration.
set -euo pipefail
source_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
fixture_root=$(mktemp -d)
trap 'rm -rf -- "$fixture_root"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=Fixture GIT_AUTHOR_EMAIL=fixture@example.test
export GIT_COMMITTER_NAME=Fixture GIT_COMMITTER_EMAIL=fixture@example.test

git init --quiet --initial-branch=main "$fixture_root/repo"
cd "$fixture_root/repo"
printf 'initial\n' > tracked
git add tracked
git commit --quiet -m initial
base=$(git rev-parse HEAD)
git remote add origin "$fixture_root/unused-remote"
git update-ref refs/remotes/origin/main HEAD
git branch --set-upstream-to=origin/main > /dev/null

output=$(bash "$source_root/scripts/status.sh" example)
[[ "$output" == *'[main]'*'clean'*'0 unpushed, 0 behind origin/main' ]]
[[ $(printf '%s\n' "$output" | wc -l) -eq 1 ]]

printf 'staged\n' > staged
git add staged
printf 'changed\n' >> tracked
printf 'untracked\n' > 'new file'
before=$(git status --porcelain=v1 --untracked-files=all)
output=$(bash "$source_root/scripts/status.sh" example)
[[ "$output" == *'CHANGED'* ]]
[[ "$output" == *'    A  staged'* ]]
[[ "$output" == *'     M tracked'* ]]
[[ "$output" == *'    ?? "new file"'* ]]
[[ $(git status --porcelain=v1 --untracked-files=all) == "$before" ]]

git add .
git commit --quiet -m local-only
output=$(bash "$source_root/scripts/status.sh" example)
[[ "$output" == *'1 unpushed, 0 behind origin/main'* ]]
[[ "$output" == *"$(git rev-parse --short HEAD) local-only"* ]]

remote_commit=$(printf 'remote-only\n' | git commit-tree "$base^{tree}" -p "$base")
git update-ref refs/remotes/origin/main "$remote_commit"
output=$(bash "$source_root/scripts/status.sh" example)
[[ "$output" == *'1 unpushed, 1 behind origin/main'* ]]
[[ "$output" != *'remote-only'* ]]

git config --unset branch.main.remote
git config --unset branch.main.merge
output=$(bash "$source_root/scripts/status.sh" example)
[[ "$output" == *'no upstream; 1 commits absent from all remote-tracking refs'* ]]
git checkout --quiet --detach
output=$(bash "$source_root/scripts/status.sh" example)
[[ "$output" == *"[detached@$(git rev-parse --short HEAD)]"* ]]
[[ "$output" == *'no upstream; 1 commits absent from all remote-tracking refs'* ]]
git update-ref -d refs/remotes/origin/main
output=$(bash "$source_root/scripts/status.sh" example)
[[ "$output" == *'no upstream; 2 commits absent from all remote-tracking refs'* ]]

# Exercise Make, recursive traversal, paths with spaces and skipped submodules.
git init --quiet --initial-branch=main "$fixture_root/parent"
cd "$fixture_root/parent"
mkdir scripts
cp "$source_root/Makefile" .
cp "$source_root/scripts/status.sh" scripts/
git -c protocol.file.allow=always submodule add --quiet "$fixture_root/repo" 'child space'
git -C 'child space' -c protocol.file.allow=always submodule add --quiet "$fixture_root/repo" nested
git -C 'child space' add .
git -C 'child space' commit --quiet -m nested
git -c protocol.file.allow=always submodule add --quiet "$fixture_root/repo" skipped
git submodule deinit --force skipped > /dev/null
git add .
git commit --quiet -m parent
output=$(make --no-print-directory status)
[[ "$output" == *'local refs only; no fetch'* ]]
[[ "$output" == *'(parent)'* ]]
[[ "$output" == *'child space '* ]]
[[ "$output" == *'child space/nested '* ]]
[[ "$output" != *'skipped'* ]]
[[ "$output" != *'Entering '* ]]
printf 'Status fixtures passed (changes, ahead/behind, no upstream, detached, recursive submodules).\n'

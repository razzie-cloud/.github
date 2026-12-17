#!/usr/bin/env bash
# Exercises the real development generator against a disposable directory.
set -euo pipefail
project_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
fixture_root="$(mktemp -d)"
trap 'rm -rf -- "$fixture_root"' EXIT
prepare() {
  go -C "$project_root/services/database-broker" run ./scripts/prepare-dev-auth.go \
    --policy "$project_root/dev/broker-clients.yml" \
    --directory "$fixture_root/auth" --deployment-id razzie-cloud-development > /dev/null
}
prepare
[[ "$(stat -c %a "$fixture_root/auth")" == 700 ]]
[[ "$(stat -c %a "$fixture_root/auth/master")" == 600 ]]
[[ "$(stat -c %a "$fixture_root/auth/chess.token")" == 444 ]]
[[ -s "$fixture_root/auth/chess.token" ]]
[[ "$(stat -c %a "$fixture_root/auth/sudoku.token")" == 444 ]]
[[ -s "$fixture_root/auth/sudoku.token" ]]
[[ "$(stat -c %a "$fixture_root/auth/gomoku.token")" == 444 ]]
[[ -s "$fixture_root/auth/gomoku.token" ]]
! cmp -s "$fixture_root/auth/sudoku.token" "$fixture_root/auth/gomoku.token"
! cmp -s "$fixture_root/auth/chess.token" "$fixture_root/auth/sudoku.token"
[[ "$(stat -c %a "$fixture_root/auth/planner.token")" == 444 ]]
[[ -s "$fixture_root/auth/planner.token" ]]
! cmp -s "$fixture_root/auth/sudoku.token" "$fixture_root/auth/planner.token"
[[ "$(stat -c %a "$fixture_root/auth/collections.token")" == 444 ]]
[[ "$(stat -c %a "$fixture_root/auth/userkv.token")" == 444 ]]
[[ "$(stat -c %a "$fixture_root/auth/watchtower.token")" == 444 ]]
[[ -s "$fixture_root/auth/collections.token" ]]
[[ -s "$fixture_root/auth/userkv.token" ]]
[[ -s "$fixture_root/auth/watchtower.token" ]]
! cmp -s "$fixture_root/auth/planner.token" "$fixture_root/auth/collections.token"
! cmp -s "$fixture_root/auth/planner.token" "$fixture_root/auth/userkv.token"
! cmp -s "$fixture_root/auth/planner.token" "$fixture_root/auth/watchtower.token"
cp "$fixture_root/auth/collections.token" "$fixture_root/collections.before"
cp "$fixture_root/auth/userkv.token" "$fixture_root/userkv.before"
cp "$fixture_root/auth/watchtower.token" "$fixture_root/watchtower.before"
cp "$fixture_root/auth/planner.token" "$fixture_root/planner.before"
cp "$fixture_root/auth/master" "$fixture_root/master.before"
cp "$fixture_root/auth/chess.token" "$fixture_root/chess.before"
cp "$fixture_root/auth/sudoku.token" "$fixture_root/sudoku.before"
cp "$fixture_root/auth/gomoku.token" "$fixture_root/gomoku.before"
prepare
cmp "$fixture_root/auth/collections.token" "$fixture_root/collections.before"
cmp "$fixture_root/auth/userkv.token" "$fixture_root/userkv.before"
cmp "$fixture_root/auth/watchtower.token" "$fixture_root/watchtower.before"
cmp "$fixture_root/auth/planner.token" "$fixture_root/planner.before"
cmp "$fixture_root/auth/master" "$fixture_root/master.before"
cmp "$fixture_root/auth/chess.token" "$fixture_root/chess.before"
cmp "$fixture_root/auth/sudoku.token" "$fixture_root/sudoku.before"
cmp "$fixture_root/auth/gomoku.token" "$fixture_root/gomoku.before"
printf 'Development auth fixtures passed (Chess, Sudoku, Gomoku, Planner, Collections, Watchtower and UserKV tokens, private permissions, idempotent regeneration).\n'

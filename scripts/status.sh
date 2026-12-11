#!/usr/bin/env bash
set -euo pipefail

show_repo() {
    local branch changes state upstream ahead behind sync commits
    branch=$(git symbolic-ref --quiet --short HEAD) || branch="detached@$(git rev-parse --short HEAD)"
    changes=$(git status --porcelain=v1 --untracked-files=all --ignore-submodules=none)
    state=clean
    if [[ -n "$changes" ]]; then state=CHANGED; fi

    if upstream=$(git rev-parse --verify --symbolic-full-name '@{upstream}' 2>/dev/null); then
        ahead=$(git rev-list --count "$upstream..HEAD")
        behind=$(git rev-list --count "HEAD..$upstream")
        sync="$ahead unpushed, $behind behind ${upstream#refs/remotes/}"
        commits=$(git --no-pager log --color=never --oneline "$upstream..HEAD")
    else
        ahead=$(git rev-list --count HEAD --not --remotes)
        sync="no upstream; $ahead commits absent from all remote-tracking refs"
        commits=$(git --no-pager log --color=never --oneline HEAD --not --remotes)
    fi

    printf '%-18s %-24s %-7s  %s\n' "$1" "[$branch]" "$state" "$sync"
    if [[ -n "$changes" ]]; then printf '%s\n' "$changes" | sed 's/^/    /'; fi
    if [[ -n "$commits" ]]; then printf '%s\n' "$commits" | sed 's/^/    /'; fi
}

if [[ $# -gt 0 ]]; then
    show_repo "$1"
else
    printf 'Repository status (local refs only; no fetch)\n\n'
    show_repo '(parent)'
    export RAZCLOUD_STATUS_SCRIPT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/status.sh"
    git submodule foreach --quiet --recursive 'bash "$RAZCLOUD_STATUS_SCRIPT" "$displaypath"'
fi

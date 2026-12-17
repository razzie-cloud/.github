#!/usr/bin/env bash
set -euo pipefail

project_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
env_file="${1:-$project_root/infra/.env}"
services=(database-broker access-gateway files notes landing chess sudoku gomoku planner devtools collections watchtower userkv)
keys=(DATABASE_BROKER_IMAGE_TAG ACCESS_GATEWAY_IMAGE_TAG FILES_IMAGE_TAG NOTES_IMAGE_TAG LANDING_IMAGE_TAG CHESS_IMAGE_TAG SUDOKU_IMAGE_TAG GOMOKU_IMAGE_TAG PLANNER_IMAGE_TAG DEVTOOLS_IMAGE_TAG COLLECTIONS_IMAGE_TAG WATCHTOWER_IMAGE_TAG USERKV_IMAGE_TAG)
tags=()
caddy_repo=razzie-cloud/caddy

latest_tag() {
  local repo="$1" refs latest tag ref
  refs="$(git -C "$repo" ls-remote --tags --refs origin)" || return
  latest="$(
    while IFS=$'\t' read -r _ ref; do
      tag="${ref#refs/tags/}"
      if [[ "$tag" =~ ^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
        printf '%s\t%s\n' "${tag#v}" "$tag"
      fi
    done <<< "$refs" | sort -t $'\t' -k1,1V -k2,2 | tail -n 1
  )" || return
  if [[ -z "$latest" ]]; then
    printf '%s: origin has no stable MAJOR.MINOR.PATCH tags\n' "$repo" >&2
    return 1
  fi
  printf '%s\n' "${latest#*$'\t'}"
}

latest_caddy_tag() {
  local refs candidates ref tag token status
  refs="$(git -C "$project_root/infra" ls-remote --tags --refs origin 'refs/tags/caddy-v*')" || return
  candidates="$(
    while IFS=$'\t' read -r _ ref; do
      tag="${ref#refs/tags/caddy-}"
      if [[ "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-r[1-9][0-9]*)?$ ]]; then
        printf '%s\n' "$tag"
      fi
    done <<< "$refs" | LC_ALL=C sort -Vr
  )" || return
  if [[ -z "$candidates" ]]; then
    printf 'infra: origin has no stable caddy-vMAJOR.MINOR.PATCH[-rN] tags\n' >&2
    return 1
  fi
  token="$(curl -q -fsS --max-time 10 --get --data-urlencode 'service=ghcr.io' \
    --data-urlencode "scope=repository:$caddy_repo:pull" https://ghcr.io/token |
    jq -er '.token | strings | select(length > 0)')" || {
    printf 'Could not get anonymous GHCR pull access for %s\n' "$caddy_repo" >&2
    return 1
  }
  while IFS= read -r tag; do
    status="$(curl -q -sS --max-time 10 --head --output /dev/null --write-out '%{http_code}' \
      --header "Authorization: Bearer $token" \
      --header 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json' \
      "https://ghcr.io/v2/$caddy_repo/manifests/$tag")" || return
    case "$status" in
      200) printf '%s\n' "$tag"; return ;;
      404) continue ;;
      *)
        printf 'GHCR returned HTTP %s for %s:%s\n' "$status" "$caddy_repo" "$tag" >&2
        return 1
        ;;
    esac
  done <<< "$candidates"
  printf 'No tagged Caddy release has a published GHCR image\n' >&2
  return 1
}

# Resolve every service before fetching or changing the environment file.
for service in "${services[@]}"; do
  tags+=("$(latest_tag "$project_root/services/$service")")
done
caddy_tag="$(latest_caddy_tag)"
caddy_image="ghcr.io/$caddy_repo:$caddy_tag"
for index in "${!services[@]}"; do
  git -C "$project_root/services/${services[index]}" fetch --no-recurse-submodules \
    origin tag "${tags[index]}"
done
git -C "$project_root/infra" fetch --no-recurse-submodules origin tag "caddy-$caddy_tag"

dozzle_tag="$(awk -F= '$1 == "DOZZLE_IMAGE_TAG" { print $2; exit }' \
  "$project_root/infra/.env.example")"
if [[ -z "$dozzle_tag" ]]; then
  printf 'DOZZLE_IMAGE_TAG is missing from infra/.env.example\n' >&2
  exit 1
fi

prometheus_tag="$(awk -F= '$1 == "PROMETHEUS_IMAGE_TAG" { print $2; exit }' "$project_root/infra/.env.example")"
grafana_tag="$(awk -F= '$1 == "GRAFANA_IMAGE_TAG" { print $2; exit }' "$project_root/infra/.env.example")"
if [[ -z "$prometheus_tag" || -z "$grafana_tag" ]]; then
  printf 'Monitoring image tags are missing from infra/.env.example\n' >&2
  exit 1
fi

source_file="$env_file"
if [[ ! -e "$source_file" ]]; then
  source_file="$project_root/infra/.env.example"
fi
mkdir -p -- "$(dirname -- "$env_file")"
temporary="$(mktemp "$env_file.tmp.XXXXXX")"
trap '[[ -z "$temporary" ]] || rm -f -- "$temporary"' EXIT

# Replace only service tag assignments, preserving operator settings and comments.
awk -v broker="${tags[0]}" -v gateway="${tags[1]}" -v files="${tags[2]}" \
  -v notes="${tags[3]}" -v landing="${tags[4]}" -v chess="${tags[5]}" -v sudoku="${tags[6]}" -v gomoku="${tags[7]}" -v planner="${tags[8]}" -v devtools="${tags[9]}" \
  -v collections="${tags[10]}" -v watchtower="${tags[11]}" -v userkv="${tags[12]}" -v caddy="$caddy_image" -v dozzle="$dozzle_tag" -v prometheus="$prometheus_tag" -v grafana="$grafana_tag" '
  BEGIN {
    count = split("DATABASE_BROKER_IMAGE_TAG ACCESS_GATEWAY_IMAGE_TAG FILES_IMAGE_TAG NOTES_IMAGE_TAG LANDING_IMAGE_TAG CHESS_IMAGE_TAG SUDOKU_IMAGE_TAG GOMOKU_IMAGE_TAG PLANNER_IMAGE_TAG DEVTOOLS_IMAGE_TAG COLLECTIONS_IMAGE_TAG WATCHTOWER_IMAGE_TAG CADDY_IMAGE DOZZLE_IMAGE_TAG PROMETHEUS_IMAGE_TAG GRAFANA_IMAGE_TAG USERKV_IMAGE_TAG", keys, " ")
    tags[keys[1]] = broker
    tags[keys[2]] = gateway
    tags[keys[3]] = files
    tags[keys[4]] = notes
    tags[keys[5]] = landing
    tags[keys[6]] = chess
    tags[keys[7]] = sudoku
    tags[keys[8]] = gomoku
    tags[keys[9]] = planner
    tags[keys[10]] = devtools
    tags[keys[11]] = collections
    tags[keys[12]] = watchtower
    tags[keys[13]] = caddy
    tags[keys[14]] = dozzle
    tags[keys[15]] = prometheus
    tags[keys[16]] = grafana
    tags[keys[17]] = userkv
  }
  match($0, /^[[:space:]]*(export[[:space:]]+)?[A-Z_]+[[:space:]]*=/) {
    key = substr($0, 1, RLENGTH)
    sub(/^[[:space:]]*export[[:space:]]+/, "", key)
    gsub(/[[:space:]=]/, "", key)
    if (key in tags) {
      if (!seen[key]++) {
        if (key == "DOZZLE_IMAGE_TAG" || key == "PROMETHEUS_IMAGE_TAG" || key == "GRAFANA_IMAGE_TAG") print
        else print key "=" tags[key]
      }
      next
    }
  }
  { print }
  END {
    for (i = 1; i <= count; i++)
      if (!seen[keys[i]]) print keys[i] "=" tags[keys[i]]
  }
' "$source_file" > "$temporary"
if [[ -e "$env_file" ]]; then
  chmod --reference="$env_file" "$temporary"
fi
mv -f -- "$temporary" "$env_file"
temporary=""

for index in "${!keys[@]}"; do
  printf '%s=%s\n' "${keys[index]}" "${tags[index]}"
done
printf 'CADDY_IMAGE=%s\n' "$caddy_image"
printf 'Updated %s; check application image publication before deploying.\n' "$env_file"

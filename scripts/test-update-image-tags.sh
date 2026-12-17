#!/usr/bin/env bash
# Offline tag selection with fake Git and GHCR.
set -euo pipefail
source_root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
fixture_root="$(mktemp -d)"
trap 'rm -rf -- "$fixture_root"' EXIT
mkdir -p "$fixture_root"/{scripts,infra,bin} "$fixture_root/services"/{database-broker,access-gateway,files,notes,landing,chess,sudoku,gomoku,planner,devtools,collections,watchtower,userkv}
cp "$source_root/scripts/update-image-tags.sh" "$fixture_root/scripts/"
cat > "$fixture_root/infra/.env.example" <<'ENV'
DOMAIN=example.test
DOZZLE_IMAGE_TAG=example-default
PROMETHEUS_IMAGE_TAG=prometheus-example
GRAFANA_IMAGE_TAG=grafana-example
ENV
cat > "$fixture_root/bin/git" <<'GIT'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" >> "$TAG_FIXTURE_LOG"
service="${2##*/}"
case "$3" in
  ls-remote)
    [[ "$service" != "${TAG_FAIL_DISCOVERY:-}" ]] || exit 1
    if [[ "$service" == "${TAG_NO_STABLE:-}" ]]; then
      printf 'hash\trefs/tags/v2.0.0-rc1\nhash\trefs/tags/latest\n'
      exit 0
    fi
    if [[ "$service" == infra ]]; then
      printf 'hash\trefs/tags/%s\n' caddy-v2.9.9-r100 caddy-v2.10.0-r9 caddy-v2.10.0-r10 \
        caddy-v2.10.0-r11 caddy-v2.11.0 caddy-v3.0.0-rc1 caddy-v02.99.0-r1
      exit 0
    fi
    printf 'hash\trefs/tags/v1.9.0\nhash\trefs/tags/v1.10.0\nhash\trefs/tags/v2.0.0-rc1\nhash\trefs/tags/v02.0.0\nhash\trefs/tags/latest\n'
    if [[ "$service" == chess ]]; then printf 'hash\trefs/tags/2.0.0\n'; fi
    ;;
  fetch) [[ "$service" != "${TAG_FAIL_FETCH:-}" ]] || exit 1 ;;
  *) exit 2 ;;
esac
GIT
cat > "$fixture_root/bin/curl" <<'CURL'
#!/usr/bin/env bash
set -euo pipefail
url="${!#}"
printf '%s\n' "$url" >> "$REGISTRY_FIXTURE_LOG"
case "$url" in
  https://ghcr.io/token)
    printf '{"token":"fixture-token"}\n'
    ;;
  https://ghcr.io/v2/razzie-cloud/caddy/manifests/*)
    case "${url##*/}" in
      v2.10.0-r10) printf '%s' "${TAG_CADDY_HTTP_CODE:-200}" ;;
      v2.11.0|v2.10.0-r11|v2.10.0-r9|v2.9.9-r100) printf '404' ;;
      *) exit 2 ;;
    esac
    ;;
  *) exit 2 ;;
esac
CURL
chmod +x "$fixture_root/bin/git" "$fixture_root/bin/curl"
export PATH="$fixture_root/bin:$PATH"
export TAG_FIXTURE_LOG="$fixture_root/git.log"
export REGISTRY_FIXTURE_LOG="$fixture_root/ghcr.log"
selection="$fixture_root/infra/operator.env"
cat > "$selection" <<'ENV'
# preserve operator selections
DOMAIN=custom.test
DOZZLE_IMAGE_TAG=operator-choice
PROMETHEUS_IMAGE_TAG=prometheus-operator
GRAFANA_IMAGE_TAG=grafana-operator
UUID_SERVER_IMAGE_TAG=keep-extra
FILES_IMAGE_TAG=old
export FILES_IMAGE_TAG=duplicate
CHESS_IMAGE_TAG=old
GOMOKU_IMAGE_TAG=old
SUDOKU_IMAGE_TAG=old
PLANNER_IMAGE_TAG=old
COLLECTIONS_IMAGE_TAG=old
WATCHTOWER_IMAGE_TAG=old
DEVTOOLS_IMAGE_TAG=old
CADDY_IMAGE=old
export CADDY_IMAGE=duplicate
ENV
chmod 0600 "$selection"
bash "$fixture_root/scripts/update-image-tags.sh" "$selection" > /dev/null
[[ "$(stat -c %a "$selection")" == 600 ]]
[[ "$(rg -c '^FILES_IMAGE_TAG=' "$selection")" == 1 ]]
rg -qx 'FILES_IMAGE_TAG=v1.10.0' "$selection"
rg -qx 'CHESS_IMAGE_TAG=2.0.0' "$selection"
rg -qx 'GOMOKU_IMAGE_TAG=v1.10.0' "$selection"
rg -qx 'SUDOKU_IMAGE_TAG=v1.10.0' "$selection"
rg -qx 'USERKV_IMAGE_TAG=v1.10.0' "$selection"
rg -qx 'PLANNER_IMAGE_TAG=v1.10.0' "$selection"
rg -qx 'COLLECTIONS_IMAGE_TAG=v1.10.0' "$selection"
rg -qx 'WATCHTOWER_IMAGE_TAG=v1.10.0' "$selection"
rg -qx 'DEVTOOLS_IMAGE_TAG=v1.10.0' "$selection"
[[ "$(rg -c '^CADDY_IMAGE=' "$selection")" == 1 ]]
rg -qx 'CADDY_IMAGE=ghcr.io/razzie-cloud/caddy:v2.10.0-r10' "$selection"
rg -qx 'DOZZLE_IMAGE_TAG=operator-choice' "$selection"
rg -qx 'PROMETHEUS_IMAGE_TAG=prometheus-operator' "$selection"
rg -qx 'GRAFANA_IMAGE_TAG=grafana-operator' "$selection"
rg -qx 'UUID_SERVER_IMAGE_TAG=keep-extra' "$selection"
rg -qx 'DOMAIN=custom.test' "$selection"
[[ "$(rg -c 'ls-remote' "$TAG_FIXTURE_LOG")" == 14 ]]
[[ "$(rg -c 'fetch --no-recurse-submodules origin tag' "$TAG_FIXTURE_LOG")" == 14 ]]
rg -q 'fetch --no-recurse-submodules origin tag caddy-v2\.10\.0-r10$' "$TAG_FIXTURE_LOG"
printf 'https://ghcr.io/token\nhttps://ghcr.io/v2/razzie-cloud/caddy/manifests/%s\n' v2.11.0 > "$fixture_root/expected-ghcr"
printf 'https://ghcr.io/v2/razzie-cloud/caddy/manifests/%s\n' v2.10.0-r11 v2.10.0-r10 >> "$fixture_root/expected-ghcr"
cmp "$REGISTRY_FIXTURE_LOG" "$fixture_root/expected-ghcr"
if rg -q 'checkout|reset|razchess|uuid-server|geoip-server|0x40hues' "$TAG_FIXTURE_LOG"; then exit 1; fi
cp "$selection" "$fixture_root/expected.env"
export TAG_FAIL_DISCOVERY=sudoku
: > "$TAG_FIXTURE_LOG"
if bash "$fixture_root/scripts/update-image-tags.sh" "$selection" > /dev/null 2>&1; then exit 1; fi
cmp "$selection" "$fixture_root/expected.env"
if rg -q 'fetch' "$TAG_FIXTURE_LOG"; then exit 1; fi
unset TAG_FAIL_DISCOVERY
export TAG_NO_STABLE=chess
: > "$TAG_FIXTURE_LOG"
if bash "$fixture_root/scripts/update-image-tags.sh" "$selection" > /dev/null 2>&1; then exit 1; fi
cmp "$selection" "$fixture_root/expected.env"
if rg -q 'fetch' "$TAG_FIXTURE_LOG"; then exit 1; fi
unset TAG_NO_STABLE
export TAG_CADDY_HTTP_CODE=503
: > "$TAG_FIXTURE_LOG"
if bash "$fixture_root/scripts/update-image-tags.sh" "$selection" > /dev/null 2>&1; then exit 1; fi
cmp "$selection" "$fixture_root/expected.env"
if rg -q 'fetch' "$TAG_FIXTURE_LOG"; then exit 1; fi
unset TAG_CADDY_HTTP_CODE
export TAG_CADDY_HTTP_CODE=404
if output="$(bash "$fixture_root/scripts/update-image-tags.sh" "$selection" 2>&1)"; then exit 1; fi
[[ "$output" == *'No tagged Caddy release has a published GHCR image'* ]]
cmp "$selection" "$fixture_root/expected.env"
if rg -q 'fetch' "$TAG_FIXTURE_LOG"; then exit 1; fi
unset TAG_CADDY_HTTP_CODE
export TAG_FAIL_FETCH=sudoku
if bash "$fixture_root/scripts/update-image-tags.sh" "$selection" > /dev/null 2>&1; then exit 1; fi
cmp "$selection" "$fixture_root/expected.env"
unset TAG_FAIL_FETCH
export TAG_FAIL_FETCH=infra
if bash "$fixture_root/scripts/update-image-tags.sh" "$selection" > /dev/null 2>&1; then exit 1; fi
cmp "$selection" "$fixture_root/expected.env"
unset TAG_FAIL_FETCH
bash "$fixture_root/scripts/update-image-tags.sh" "$fixture_root/infra/new.env" > /dev/null
rg -qx 'DOZZLE_IMAGE_TAG=example-default' "$fixture_root/infra/new.env"
rg -qx 'PROMETHEUS_IMAGE_TAG=prometheus-example' "$fixture_root/infra/new.env"
rg -qx 'GRAFANA_IMAGE_TAG=grafana-example' "$fixture_root/infra/new.env"
rg -qx 'CHESS_IMAGE_TAG=2.0.0' "$fixture_root/infra/new.env"
rg -qx 'GOMOKU_IMAGE_TAG=v1.10.0' "$selection"
rg -qx 'SUDOKU_IMAGE_TAG=v1.10.0' "$fixture_root/infra/new.env"
rg -qx 'CADDY_IMAGE=ghcr.io/razzie-cloud/caddy:v2.10.0-r10' "$fixture_root/infra/new.env"
sed '/^PROMETHEUS_IMAGE_TAG=/d; /^GRAFANA_IMAGE_TAG=/d' "$selection" > "$fixture_root/infra/older.env"
bash "$fixture_root/scripts/update-image-tags.sh" "$fixture_root/infra/older.env" > /dev/null
rg -qx 'PROMETHEUS_IMAGE_TAG=prometheus-example' "$fixture_root/infra/older.env"
rg -qx 'GRAFANA_IMAGE_TAG=grafana-example' "$fixture_root/infra/older.env"
printf 'Image-tag selection fixtures passed (app releases, Caddy publication, atomic failures).\n'

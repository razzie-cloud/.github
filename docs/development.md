# Local development and maintenance

See the [README](../README.md) for the platform overview and first run.

## Development

Every UI change includes English and Hungarian copy. Run `make test-localization`
and see [the localization guide](localization.md) for catalog locations, automated
checks and adding a language.

Run `make status` from the parent root for a compact summary of the parent and
each initialized subrepo: branch (or detached HEAD), `clean` / `CHANGED` working
tree, and unpushed/behind commit counts relative to its upstream. Changed files
(staged, unstaged and untracked) and unpushed commits appear indented below the
repo; clean repos with no unpushed commits take one line. Without an upstream,
it counts and lists commits absent from all local remote-tracking refs instead.
The command uses local refs only; fetch first if you need current remote state.
Uninitialized submodules are skipped. Check the helper with
`bash scripts/test-status.sh`.

Run `make push` to show that status and each push destination, then confirm once
with `y` or `Y` to push every initialized subrepo's current branch and all local
tags to its configured upstream remote. Any other answer (or no input) cancels.
Every subrepo must have a branch with an upstream before any pushes begin.
Uncommitted files are left as they are; the parent repository and other local
branches are not pushed. Pushes stop on the first failure; earlier successful
pushes remain published. Tag pushes may trigger release workflows.

### Chess bots

The main `docker-compose.yml` includes the private chess bot worker. Set a fresh
`CHESS_BOT_TOKEN` of at least 32 characters in the ignored `.env` (generate with
`openssl rand -hex 32`). Ordinary `docker compose up --build -d` starts it with
Chess. For an already-running stack, update only these two services with:

```sh
docker compose up --build -d --no-deps chess chess-bot
```

The worker runs one search at a time, with a hard 1.25 CPU / 512 MiB limit and
eight accepted jobs including its current turn. `CHESS_BOT_QUEUE_SIZE` can set
that limit from 1 to 32. New-game forms offer Stockfish or Patricia and five
relative difficulties for standard, Fischer random and custom games. Bot turns survive worker/Chess restarts in
Chess's PostgreSQL outbox. No engine or webhook port is exposed to the host.
The worker is also included with the `docker-compose.none.yml` broker-auth
override and keeps its independent bot token in that mode. When upgrading the
old Stockfish-only stack, stop old Chess processes before enabling engine
selection and remove the obsolete Stockfish container after rollout; see the
[upgrade notes](../services/chess/docs/bots.md#upgrade-from-the-stockfish-only-worker).

The engine process exits after each search. For the former Stockfish-only image,
in a local idle sample on 27 November 2026, Docker reported about 7 MiB memory and 0.00% CPU across three
snapshots; cgroup CPU averaged 0.28% of one core over 13 seconds including health
checks. The worker process RSS was about 11 MiB; another 86 MiB was reclaimable
container file cache. Values vary with recent work and cache pressure. The prior
active saturation check peaked near 209 MiB. These are measurements, not memory
reservations. See the [worker reference](../services/chess/docs/bots.md).

### Run the complete local stack

Run the commands in this guide from the parent repository root.

With Go 1.27+, Git/GitHub SSH access, and Docker Compose installed, use:

```sh
make local-up
```

The helper in `scripts/local-up.go` checks the local Docker endpoint and daemon,
initializes only missing submodules at their pinned commits, and creates `.env`
from the example when absent. New configuration gets independent random PostgreSQL,
Valkey, chess-bot and S3-demo credentials plus the host user/group IDs. Explicit
credential environment overrides are retained in a new file. `.env` is created
with mode 0600; an existing file is never rewritten or used to rotate initialized
backend passwords.

Every launch prepares development broker credentials from the current policy,
including tokens for newly added apps such as Planner. Existing credential contents
stay unchanged. It validates Compose before creating containers, then runs
`up --build --detach --wait --wait-timeout 300`. Startup errors stop the helper and
show container status plus a targeted logs command. Builds may take several minutes.
It never switches Docker contexts, resets submodule checkouts or removes volumes.

For advanced/manual startup with an existing valid `.env`, the equivalent is:

```sh
make local-auth
docker compose config --quiet
docker compose up --build --detach --wait --wait-timeout 300
```

After changing the broker client policy, rerun `make local-up` (or `make local-auth`
when managing containers yourself). Do not start token-authenticated services
before generating their bind-mounted credentials. If an existing `.env` is invalid,
fix the reported values explicitly; changing an environment password alone does
not rotate a password already stored in PostgreSQL or Valkey.

Check the helper without starting real containers:

```sh
go test scripts/local-up.go scripts/local-up_test.go
bash scripts/test-local-auth.sh
```

The startup fixtures cover a fresh checkout, preserved settings, missing submodules,
new token preparation, local/remote Docker endpoints and early failure/retry.

Caddy Docker Proxy discovers routes from container-level `labels` in
`docker-compose.yml`, using the same ordered routing pattern as Swarm. Rerun
`make local-up` after adding an app or changing its labels; Compose recreates
affected containers and the proxy reloads automatically from Docker events.
No separate Caddyfile or forced proxy recreation is needed. Caddy mounts the
local Docker socket read-only for discovery; as with Dozzle, this grants Docker
API access and requires a trusted local daemon. Its admin API stays private on
container loopback, and only the shared HTTP port is published on host loopback.

Compose builds all nine first-party services with their `Dockerfile.dev` and
tags them as `razcloud-<service>:dev`. Air automatically rebuilds and restarts
each service when its source or embedded assets change. The separate chess bot
worker builds from `services/chess/Dockerfile.bot`; rebuild it after worker source changes.

The public homepage is at <http://localhost:8080>. Compose builds the independent
`services/landing/` submodule. Its optional `LANDING_APPS_FILE` JSON mount defaults to the example containing Files, Notes, Chess, Sudoku, Planner and Dev Tools. Domain, scheme and `LOCAL_PORT` are rendered at container
startup. Recreate containers after port or external config changes; Air handles
source and asset changes automatically. One landing service uses `PAGE_MODE=both`
to serve the public apex and <http://home.localhost:8080> by Host on the same port.
Home requires signed identity; Compose waits for gateway readiness before starting
landing. Both pages share startup and restart availability. After upgrading from
two containers, explicitly remove the obsolete Home container after rollout.
Home uses forward auth for HTML and callbacks. Gateway `HOME_ORIGIN` sends direct sign-ins
there; app SSO retains its requested destination. Files, Notes, Chess, Sudoku, Planner and Dev Tools receive Home as
`LANDING_ORIGIN`. Gateway receives the public landing origin and uses HOME_ORIGIN
for its signed-in logo; sign-out switches it back to the public landing page.
The service name opens the app. Home links to gateway device/session management.

Find the `bootstrap.token_created` event and its `bootstrap_token` field in the
gateway logs. Open <http://auth.localhost:8080>, create the first administrator
using that token and a passkey, then sign in. The token
is logged only when first generated; keep the initial logs until setup is done.

Open <http://whoami.localhost:8080> for the protected
`traefik/whoami` demo. It redirects to the gateway for sign-in, then returns to
whoami with a separate app session.
Whoami displays the verified `X-Auth-Request-User` and `X-Auth-Request-Name`
headers. Signing out at the gateway revokes access to the demo.

Use the exact hostnames above to keep their host-only cookies separate. Modern
browsers resolve `.localhost` names to loopback and treat HTTP on these hosts as
secure contexts, allowing passkeys without certificates. All local services use
port `8080`; `LOCAL_PORT` in `.env` changes that port for every hostname. Use the
same port in your browser and URI-unreserved characters for `POSTGRES_PASSWORD`
and `VALKEY_PASSWORD`, as documented in `.env.example`.

Open <http://files.localhost:8080> for the files UI. Use this exact hostname to
isolate its app cookie from the gateway and whoami: host-only cookies are shared
across ports on the same host. Public share links use
`http://shared-files.localhost:8080/s/<token>` on the same shared port.
Use **Share** beside an entry or **Sharing** in the directory toolbar
to create read-only file/folder links with an optional password. The sharing
hostname permits unauthenticated visitors and only exposes share/static routes;
management requests on the Files hostname use forward authentication.

Open <http://logs.localhost:8080> for Dozzle's container logs
(`DOZZLE_IMAGE_TAG` selects its image). It requires an administrator account:
every request, including `/_auth/callback`, goes through the gateway's
`/forward_auth/admin` endpoint. Regular users receive 403.
Dozzle has no directly published port; Caddy is its only host entry point.
Container actions and shell access are disabled.

Dozzle's [forward-proxy authentication](https://dozzle.dev/guide/authentication/forward-proxy)
normally reads `Remote-User`, `Remote-Name`, and optional `Remote-Email`,
`Remote-Filter`, and `Remote-Roles`. We configure `DOZZLE_AUTH_HEADER_USER` as
`X-Auth-Request-User` (stable account UUID) and `DOZZLE_AUTH_HEADER_NAME` as
`X-Auth-Request-Name` (username). No email header is needed. Caddy strips supplied
identity and `Remote-*` headers before copying the gateway's verified identity.
Administrator authorization comes from the gateway's current database role.
Dozzle's settings persist in the `dozzle_data` volume. Its Docker socket mount
is read-only, but that does not restrict Docker API operations; only run this
setup against a trusted local daemon.

### Caddy metrics

Open <http://metrics.localhost:8080> (or `LOCAL_PORT`) as a gateway administrator.
Grafana's data source and English/Hungarian dashboards are already provisioned;
there is no separate Grafana account/password setup. Home’s Administration
section links to Metrics beside Logs. Every path uses the same
`/forward_auth/admin` check as Dozzle. Signed-in regular users receive 403.
Use Gateway to sign out.

Prometheus scrapes Caddy every 30 seconds on a private `monitoring` network.
Neither Prometheus nor the Caddy metrics listener publishes a host port. Local
Caddy keeps its admin API on loopback. Local metrics also enable
`observe_catchall_hosts` because browser Host headers include `LOCAL_PORT`;
production keeps the default restriction to configured hosts. `make local-up` starts the two additional
services and creates the `prometheus_data` and `grafana_data` named volumes
automatically, preserving existing credentials and data. Shared settings live in
`infra/monitoring/`; `PROMETHEUS_IMAGE_TAG` and `GRAFANA_IMAGE_TAG` optionally
override the pinned local image selections.

Prometheus has a 512 MiB / 0.5 CPU limit and a 15-day / 2 GB retention threshold;
Grafana has a 512 MiB / 0.5 CPU limit. Allow additional disk space for WAL/head
files. See [production operations](../infra/docs/operations.md#caddy-usage-metrics)
for panel semantics and Swarm-managed storage.

### Static asset caching

For a new service, follow the
[static asset cache integration guide](caddy-static-asset-cache.md).

Compose builds a custom Caddy image from `infra/caddy` and runs `caddy docker-proxy`.
The image's `static-assets.caddy` supplies shared cache snippets; host routes
come from container labels on the project's web network. Bundled GET/HEAD
assets for Landing, Home, Gateway, Files, Notes, Chess, Sudoku, Planner and Dev Tools go directly
to the embedded file handlers. Caddy strips identity and credentials on these
branches. Share content, HTML and application requests use their normal routes.
Dozzle checks the current admin role before sending build files through the
cache.

Set `CADDY_STATIC_CACHE_POLICY=asset_cache_disk` in local `.env` and recreate
Caddy to test the disk cache. The default `asset_cache_off` also disables
browser caching on these routes so Air rebuilds are visible on reload.
Caddy fills `.local/caddy-cache` on demand. It uses a five-minute shared
lifetime for complete GET responses and a 4 MiB per-response limit. Range and
query-string requests go directly to the asset origin. Compare two ordinary
GETs with curl and look for a `Cache-Status` hit on the second.

To run the counted loopback regression test against the actual generated routes,
export the running proxy configuration and use a matching custom Caddy binary:

```sh
docker compose exec -T caddy cat /config/caddy/Caddyfile.autosave > /tmp/razcloud-routes.caddy
python3 scripts/test-caddy-assets.py /path/to/custom/caddy /tmp/razcloud-routes.caddy
```

The test substitutes disposable loopback upstreams and cache storage.
For the production mount, promotion and rollback, see
[Swarm asset caching](../infra/docs/operations.md#static-asset-caching).

### Automatic recompilation

The main Compose file uses development images for Gateway, Broker, Files,
Notes, Chess, Sudoku, Planner, Dev Tools and Landing. After the initial `.env` and `make local-auth` setup:

```sh
docker compose up --build -d
docker compose logs -f files
```

Each service's `Dockerfile.dev` runs pinned [Air](https://github.com/air-verse/air)
with its local `.air.toml`. The source is mounted read-only at `/src`; generated
binaries and logs stay in `/tmp/air`, and a separate named Go build cache per
service survives container recreation. Polling supports Docker Desktop and WSL
mounts. The first compilation can take longer; development health checks allow
three minutes before counting failures.

Files, Notes, Chess, Sudoku, Planner, Dev Tools and Landing development images run as `DEV_UID:DEV_GID`
(both default to 1000) so they can read source files restricted to your host
user. Set these in `.env` to `id -u` / `id -g` before the first build if needed;
standalone builds accept the same values as Docker build arguments. Broker and
Gateway retain their existing root identity for mounted secret access.

Saving Go source, templates, CSS, JavaScript, images, fonts or embedded SQL/JSON/TSV
data rebuilds and restarts the affected service. Reload the browser after Air's
`running...` message to see the updated assets. Build errors appear in container
logs and stop the old process until the next successful build. Air sends an
interrupt on restart, allowing up to 25 seconds for graceful shutdown.

Go modules are downloaded into each image during its build. After changing
`go.mod`/`go.sum`, rebuild that service with the same Compose command (append its
name to limit the build). The broker remains on the internal network, so it
cannot fetch new dependencies at runtime. Restart a service after editing its
`.air.toml`; recreate it after environment or external configuration changes,
including `LANDING_APPS_FILE`. Production Dockerfiles and Swarm are unchanged.

For explicit legacy broker authentication, use
`docker compose -f docker-compose.yml -f docker-compose.none.yml up --build -d`.
This uses the same development images, source mounts and build caches, while
disabling only broker token authentication and removing its auth mounts. Gateway
passkey sign-in and app SSO remain enabled. Both modes keep the existing
database/session volumes.

The development Dockerfiles also work independently: build with
`docker build -f Dockerfile.dev -t <service>:dev .` from the service directory,
then bind-mount that directory read-only at `/src` when running the image and
supply the service's usual environment and dependencies. For example, Landing's
standalone public mode needs no database:

```sh
docker build -f services/landing/Dockerfile.dev -t razcloud-landing:dev ./services/landing
docker run --rm --init -p 127.0.0.1:8080:8080 \
  -v "$PWD/landing:/src:ro" -e DOMAIN=localhost -e SCHEME=http \
  -e PUBLIC_PORT=8080 razcloud-landing:dev
```

### Host browser troubleshooting

Caddy publishes one HTTP port, bound to `127.0.0.1`, and routes requests by their
`.localhost` hostname. Host-browser access to an HTTP server in WSL2 using
`app.localhost:8080` has been verified in this setup. With WSL2/VMs, check
loopback forwarding and hostname resolution in the actual host OS browser if
an app is unreachable; a successful request inside Linux alone does not verify
host browser access.

Keep the separate hostnames: app cookies are shared across ports on the same
host. Use HTTP and the shared `LOCAL_PORT`, rather than opening the IP address.
In the gateway page's browser console, `window.isSecureContext` should be `true`
and `typeof PublicKeyCredential` should be `"function"` for passkey support.

For command-line clients that do not resolve `.localhost`, use an explicit
loopback mapping:

```sh
curl --resolve files.localhost:8080:127.0.0.1 http://files.localhost:8080/
```

### Slow pages and intermittent proxy timeouts

When even tiny static assets wait seconds before their first byte, compare HAR
request timings with Caddy's upstream errors. If the backend responds immediately
over its own loopback interface but Caddy logs `dial tcp ...:8080: i/o timeout`,
check the Docker bridge for duplicate MAC addresses:

```sh
docker --context default network inspect razcloud_web --format '{{range .Containers}}{{.Name}} {{.IPv4Address}} {{.MacAddress}}{{println}}{{end}}'
docker --context default network inspect razcloud_backend --format '{{range .Containers}}{{.Name}} {{.IPv4Address}} {{.MacAddress}}{{println}}{{end}}'
```

Each container interface on the same network needs a unique MAC. A duplicate
between the gateway and Notes can make authentication traffic and Notes traffic
switch the bridge's forwarding entry between their interfaces. TCP retransmissions
then produce long waits even though DNS, SQL and page rendering are fast.

Docker Engine 25.0.0 has a documented duplicate-MAC bug. Upgrade the engine to a
patched release, then **recreate** affected containers; restarting them alone can
retain the bad addresses. See the [Docker release note](https://docs.docker.com/engine/release-notes/25.0/#2503).
After the host upgrade, from the parent checkout:

```sh
docker --context default compose up -d --force-recreate --no-build --pull never
```

This uses existing images and preserves named database volumes. Recheck both
networks for duplicates and repeat the browser load. A host Docker upgrade is an
operator action, separate from service-source changes or ordinary validation.

### Disposable S3 demo

For an optional disposable S3 demo, set a fresh `S3_DEV_PASSWORD` in `.env` and
start `docker compose --profile storage-demo up --build -d`. The development
fixture creates an in-memory `files-demo` bucket. In Files, add a custom S3
connection with endpoint `http://s3-demo:9000`, region `us-east-1`, path-style
addressing, access key `files-dev`, and that development password. Choose Read-only
or Writable, then create a directory for `files-demo` with optional rclone crypt.
Demo objects disappear when the fixture restarts. The private HTTP exception is
limited to `s3-demo:9000`; normal vendor connections use public HTTPS. Only use
these credentials with the local demo.

### Notes

Open `http://notes.localhost:8080` after signing in. Notes starts with a storage
setup screen. Add an S3 connection under Storage (provider, endpoint, region,
path-style option, credentials and access policy), then attach a notebook to a
bucket/prefix. Optional encryption uses rclone crypt passwords and naming options,
including verification for existing encrypted data and downloadable recovery.

With `storage-demo` enabled, use endpoint `http://s3-demo:9000`, region `us-east-1`,
path-style addressing, access key `files-dev`, and `S3_DEV_PASSWORD`. Choose bucket
`files-demo` and a dedicated prefix, such as `my-notes`. This bucket is in-memory.
Durable provider credentials are entered in the same UI; no NOTES_S3_* credential
variables are needed. Notes owns its PostgreSQL settings and secrets rather than
sharing Files records. Back up these durable settings and crypt recovery passwords;
its content index and River scan progress can be rebuilt from S3.

Saves use underlying S3 ETags, including encrypted notes, and retain conflicting
drafts. Every Notes management path uses /forward_auth. Notes authorizes rebuild/status and
shared-connection management internally from the verified signed admin role,
following Files; notebook lookups remain owner-scoped. See
[Notes configuration and recovery](../services/notes/README.md).

Notes shares use `http://shared-notes.localhost:8080/s/<token>` (or `LOCAL_PORT`).
The public host strips identity, allows only `/s/*` and `/static/*`, and remains
outside the gateway allowlist. Notes checks the database on every public request;
no NATS grant or extra credentials are needed. Share individual notes/diagrams or
whole books from Notes, with optional passwords/expiration. Share records are
part of durable PostgreSQL backups.

### Local stack internals and cleanup

The root [docker-compose.yml](../docker-compose.yml) builds all nine first-party
services from their independent checkouts using `Dockerfile.dev`, with read-only source
mounts and named Go build caches for automatic recompilation.
The homepage joins only the web network, is public, and has no database dependency.
The broker provisions PostgreSQL databases for Gateway, Files, Notes, Chess, Sudoku and Planner
and the gateway's numbered Valkey database. The gateway discovers
its credentials through `REDIS_URI_FROM` using `/v1/instances/valkey/access_gateway/uri`.
Valkey requires the local `VALKEY_PASSWORD`; `VALKEY_IMAGE_TAG` selects a 9.1.0+
image with database ACL support. Database 0 holds broker metadata; the other 15
databases are available to applications. Each first-party consumer mounts its own token file and includes its public client
ID in discovery URLs. `dev/broker-clients.yml` declares exact grants; `make local-auth`
uses the broker CLI to generate independent ignored development credentials. See
[broker authentication](database-broker-auth.md) for both Compose modes and production
TLS. The broker waits for PostgreSQL, Valkey and NATS health checks before starting. Caddy
checks every Planner, Sudoku, Chess, Notes, Files and whoami management request,
including the SSO callback, with the gateway's
`/forward_auth` endpoint, and Dozzle requests with `/forward_auth/admin`, before
proxying them. Only Caddy publishes a port, bound to loopback; the broker and
data stores stay on an internal network. This setup
is for local development; the Swarm deployment remains under `infra/`.

Compose prepares a NATS identity on first startup in both broker auth modes.
It imports any existing identity from `.local/nats/` and stores the private
files in `nats_identity`. NATS runs on the private backend network.
Files uses the `nats/files` instance for best-effort share cache invalidation.
For a new consumer, grant the exact `nats` instance in `dev/broker-clients.yml`,
rerun `make local-auth`, and fetch the JSON credentials for that instance.
See the [broker's JetStream reference](../services/database-broker/docs/reference.md#nats-jetstream).

PostgreSQL, Valkey, NATS and Dozzle use named volumes, preserving accounts, files
configuration, sessions, broker credentials, and log viewer settings across
container recreation. Back up `nats_identity` with the `nats_data` volume,
which stores resolver claims and JetStream data. Valkey uses AOF with an every-second fsync and a separate
ACL file; the broker saves ACLs before publishing new credentials. Keep both
together in backups. The initial admin password is hashed into the ACL file on
first start; changing `.env` alone does not rotate it in an existing volume.
Stop the stack with
`docker compose down`. To deliberately erase local accounts, sessions, broker credentials, files
configuration, and crypt recovery secrets, use `docker compose down --volumes`.

When updating an existing Dragonfly demo, rename `DRAGONFLY_PASSWORD` to
`VALKEY_PASSWORD` in `.env`, remove `DRAGONFLY_IMAGE_TAG`, and add
`VALKEY_IMAGE_TAG` from `.env.example`. Start the stack again and sign in again.
PostgreSQL accounts and passkeys remain; Dragonfly sessions are not migrated.
The old Dragonfly container can be removed explicitly after the switch is verified.

Validate the configuration without starting containers:

```sh
docker compose config --quiet
```

### Run service checks

Production Dockerfiles use Distroless static runtime images, including the S3
demo. Local `Dockerfile.dev` images retain Go and Air. The service binaries accept
`healthcheck` to probe local `/readyz` without a shell or external HTTP client,
using `SERVICE_PORT` (default `8080`). For a TLS-enabled broker, the probe uses
its loopback `HEALTH_PORT` (default `8081`). Probes return exit code 0 only for
HTTP 200 and time out after two seconds. Existing runtime user IDs are preserved
so mounted broker secrets keep their access permissions.

All nine platform Go modules, including the landing service, declare Go 1.27. Run Go
commands from the individual service directory; this parent has no Go module or workspace.

```sh
(cd access-gateway && go build ./... && go test ./...)
(cd database-broker && go build ./... && go test ./internal/config ./internal/broker ./internal/router ./internal/util)
(cd files && go build ./... && go vet ./... && go test ./...)
(cd notes && go build ./... && go vet ./... && go test ./...)
```

The broker's full `go test ./...` suite also starts PostgreSQL, Dragonfly, and Valkey
containers through testcontainers and needs a reachable local Docker daemon.
See [AGENTS.md](../AGENTS.md) for architecture, configuration, checks, and current
integration limitations. See [database-broker/README.md](../services/database-broker/README.md)
for its API, [access-gateway/README.md](../services/access-gateway/README.md)
for passkey setup, device onboarding, and admin user management, and
[infra/nixos/README.md](../infra/nixos/README.md) for host setup.

## Updating components

For first-time Swarm deployment from a new operator environment, follow the
[deployment cookbook](deployment-cookbook.md) before using `make deploy-latest`.

Commit component changes in that component's repository, publish the commit to
its remote, then record the new pointer in the parent:

```sh
git -C services/database-broker status
# Commit and push the component changes using your development workflow.
git add database-broker
git commit -m "Update database-broker"
```

Use the same process for the other components. The parent records only their
commit IDs: uncommitted and untracked component files are not included. Publish
component commits before publishing parent commits that reference them.

Parent pointers record source checkouts independently of deployment releases.
Service releases do not require version-only commits here or in infra.

To select the newest stable service releases and published Caddy build:

```sh
make latest-tags
make config
# Once the tagged images have been published, deploy explicitly:
make deploy
```

`latest-tags` uses Bash, Git, awk, GNU coreutils (`sort -V`), curl, and jq. It selects the highest
numeric stable release tag (`MAJOR.MINOR.PATCH`, with an optional `v` prefix)
for the nine platform services (gateway, broker, Files, Notes, Chess, Sudoku,
Planner, Dev Tools and landing),
fetches it into each service repository, and
writes those image tags to ignored `infra/.env`. It also selects the newest
infra tag of the form `caddy-vMAJOR.MINOR.PATCH[-rN]` with a published GHCR
image and writes its full reference as `CADDY_IMAGE`. UUID, GeoIP and 0x40hues use
fixed stack defaults with optional overrides in `.env`; this command does not
query their remotes or change their overrides.
If an existing file lacks `DOZZLE_IMAGE_TAG`, it adds the default
from `infra/.env.example`; an existing operator-selected value is preserved.
It preserves other settings and leaves branches, checkouts, and parent submodule
pointers unchanged. Prereleases are excluded. Application tag discovery checks
Git releases. Caddy selection also checks the registry manifest.

The file is initialized from `infra/.env.example` when absent. Review it before
deploying; edit it to pin older releases. `make config` and `make deploy` delegate
to infra's Makefile without fetching new tags. `make deploy-latest` selects
releases and then deploys. Use `INFRA_ENV_FILE=/absolute/path` to select another
file, or pass image tags, `DOCKER_CONTEXT`, and `STACK_NAME` as Make command-line
assignments. See [infra/README.md](../infra/README.md) for standalone use.

## Signed identity between services

Files and Notes in this stack set `ACCESS_GATEWAY_URL=http://access-gateway:8080`.
They fetch `/.well-known/paseto-keys` at startup and refresh expired public-key
sets on use. Caddy strips incoming `X-Auth-Request-Token` and copies the gateway's
PASETO beside UUID/name. Assertions bind the app origin, method, URI and identity;
both apps use the signed current admin role for all app-owned admin actions,
including shared-connection controls and Notes maintenance APIs. Legacy proxy
mode never grants admin rights; unsigned role markers grant no authority. Public
shares and private health probes keep their existing access rules. Keys rotate daily in shared
Redis/Valkey with overlapping public keys. Discovery outages cannot extend trust
past cached expiry. Upgrade/publish the gateway before enabling verification in
Files/Notes; select published images before rollout. See the gateway's
[signed identity contract](https://github.com/razzie-cloud/access-gateway/blob/master/docs/reference.md#signed-proxy-identity).

## Planner

Planner serves the reviewed manual ticket boards at `http://planner.localhost:8080`.
Run `make local-auth` after updating the broker policy so its new `planner.token`
exists, then use the usual Compose build/start workflow. It owns a dedicated
`postgres/planner` database, verifies Gateway assertions and needs no S3/Valkey
backend. Existing data remains in PostgreSQL; back it up with the other app databases.
See the [service reference](../services/planner/docs/reference.md) and
[verification record](../services/planner/docs/verification.md). Its component/infra commits
and image must be published before a remotely usable parent pin or Swarm rollout.

## Dev Tools

`make local-up` prepares and builds Dev Tools at `http://devtools.localhost:8080`
with Air, a read-only source mount and a named Go build cache. No database,
broker policy/token, extra secret or storage volume is needed. Signed Gateway
identity protects tool pages and the DNS API; GET/HEAD static assets are public.
The gateway allowlist includes the exact local origin and Caddy strips incoming
identity before forward auth.

The [25-tool directory](../services/devtools/docs/expansion.md) groups tools into seven
categories, with search and personal favorites. All transformations except DNS
run in the browser. Tool navigation discards inputs/results. DNS sends only name/type to the app and then to the configured
JSON DoH resolver. `DEVTOOLS_DNS_DOH_URL` defaults to Cloudflare and must be an
operator-controlled HTTPS JSON endpoint. See the [app guide](../services/devtools/README.md)
and [verification](../services/devtools/docs/verification.md). Publish the component
repository/image before publishing a parent pin or selecting a Swarm release.

### Gomoku

`make local-up` builds the new independent Gomoku checkout, including pinned
Rapfi and its matching weights, and prepares `.local/broker-auth/gomoku.token`
before starting containers. No operator engine secret or manual network download
is needed. The first engine build requires network access and a C++ toolchain in
its build stage. Its own database is provisioned through `postgres/gomoku`.

Use `gomoku.localhost:${LOCAL_PORT}` for signed-in play and
`shared-gomoku.localhost:${LOCAL_PORT}` for guest/view links. Each app container
runs one bounded Rapfi search at a time (1.25 CPU / 512 MiB); no bot worker service
is needed. Existing services, settings and volumes are preserved. Remote
commit/image publication remains pending as described in
[the handoff](../services/gomoku/docs/release.md).

## Collections

Collections serves private typed collections at `http://collections.localhost:8080`.
The parent Compose service builds its independent Air image, verifies signed
Gateway identity and discovers its scoped `postgres/collections` database.
`make local-up` prepares `collections.token` with the other development credentials
before containers start, preserving existing `.env`, secrets and volumes.

Collections is an independent Git submodule. `make local-up` initializes missing
submodules at their pinned commits before preparing credentials and containers.
Keep app source in its own repository and publish component commits before parent pins.

Use [the service guide](../services/collections/AGENTS.md) and
[verification record](../services/collections/docs/verification.md) for Go, disposable
PostgreSQL, browser and restore checks. Back up its whole database; schema history
is explanatory and cannot restore removed values. English/Hungarian UI, shared
account identity, stable navigation and draft conflict guards follow Planner.

## Watchtower

Use `make local-up` with the independent Watchtower checkout present. Air serves
`http://watchtower.localhost:8080` with LOCAL_PORT overrides. The signed Gateway
identity scopes all monitors, results and inbox items. Tests and live checks use
the same public HTTPS policy. The [module guide](../services/watchtower/README.md) covers
disposable database and Chromium checks. Watchtower is an independent Git submodule;
scheduling is opt-in. Set `WATCHTOWER_SCHEDULING_ENABLED=true` in the local
environment and rerun `make local-up` to exercise it. Local startup prepares the
shared service token for the private Gateway listener. See the
[Swarm scheduling guide](../infra/docs/operations.md#watchtower-scheduling).

## Manual Watchtower ingestion into Collections

Local Compose enables the example pair on the existing browser origins using
LOCAL_PORT. Collections additionally listens privately on 8082; there is no
published port, Caddy route, Gateway origin, credential file or startup dependency.
The default, storage-demo and broker-none modes share this configuration.
Use trusted local networks: this HTTP channel carries durable bearer secrets.
Full database backups now contain pairing/connection material and must be protected.
The public source fetcher still permits only its existing guarded HTTPS policy.

Create a collection with typed fields, save a Watchtower monitor, choose its delivery
trigger and connect. Approve the target/mapping in Collections. Run history separates
observation and delivery outcomes; explicit retry never fetches again. Pending retries
expire with history. Collections Connections can pause/revoke even if Watchtower is
offline. Revocation preserves appended rows. Disabled accounts cannot start signed
manual requests, but grant revocation remains a separate owner action.

Run `python3 scripts/test-ingestion-config.py` for offline interpolation/boundary
checks. The separate `tests/watchtower-collections` Go module coordinates the real
browser flow with production handlers, signed loopback fixtures, independent pools
and injected price data. From that directory run `go test -race ./...` with disposable
loopback TEST_DATABASE_URL and CHROMIUM_EXECUTABLE_PATH. INGEST_SCREENSHOTS preserves
its bilingual/theme/width screenshots. Component fixture source remains in each
independent repository. No operational stack or public source is used.

For production enablement, rollback and restore, follow
[infra operations](../infra/docs/operations.md#manual-watchtower-ingestion).

## Local Watchtower Telegram

`make local-up` preserves or creates a separate 32-byte hex key at
`.local/watchtower-auth/telegram.key`. Set `WATCHTOWER_TELEGRAM_ENABLED=true`
to enable bot settings and delivery. The private Gateway check runs even
with scheduling off. Use a dedicated test bot and synthetic monitor data.
The [Watchtower guide](../services/watchtower/README.md#telegram) covers
pairing, consent, retries and recovery. Default startup needs no bot.

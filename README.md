# Razzie Cloud

<img src="docs/brand/razzie-cloud-logo.png" width="96" alt="Razzie Cloud logo">

A self-hosted platform with shared passkey sign-in, database provisioning, and an
S3 file manager. This parent repository brings the services together for local
use and tracks their independent repositories as Git submodules.

Service checkouts live under `services/`; deployment infrastructure stays in `infra/`.

| Repository | What it does |
| --- | --- |
| [access-gateway](services/access-gateway/README.md) | Passkey accounts, device enrollment, user management, and shared sign-in for protected apps |
| [database-broker](services/database-broker/README.md) | Provisions per-service PostgreSQL databases, Valkey databases, and NATS JetStream accounts |
| [userkv](services/userkv/README.md) | Private per-user JSON preferences with app-controlled read access. |
| [files](services/files/README.md) | Browse, upload, and share S3 files, with optional rclone encryption |
| [notes](services/notes/README.md) | Markdown notes with user-managed S3 connections, optional rclone encryption, and search |
| [chess](services/chess/README.md) | Private guest/bot matches, permanent Sessions/Archive history and curated mate puzzles |
| [gomoku](services/gomoku/README.md) | Freestyle games with guests or Rapfi, custom boards, undo, history and tactical puzzles |
| [sudoku](services/sudoku/README.md) | Five random-game difficulties, saved attempts, and numbered puzzle collections |
| [planner](services/planner/README.md) | Private manual ticket boards, reusable types, Markdown cards and color swatches |
| [collections](services/collections/README.md) | Private typed collections, records, saved tables and CSV/JSON transfer |
| [watchtower](services/watchtower/README.md) | Manual public JSON observations, change tracking and private inbox notifications |
| [devtools](services/devtools/README.md) | Private browser developer tools with bounded DNS lookups |
| [landing](services/landing/README.md) | Public landing page and authenticated Home with personal welcome and app links |
| [infra](infra/README.md) | Deploys the platform with Docker Swarm and Caddy; includes optional NixOS host configuration |

Caddy checks app access with the gateway. Services ask the broker for a database
connection, then connect directly to their data stores. File contents stay in S3.

## Try it locally

You need Git with GitHub SSH access, Go 1.27 or newer, and Docker with the
Compose plugin connected to a local daemon.

```sh
git clone --recurse-submodules git@github.com:razzie-cloud/.github.git razcloud
cd razcloud
make local-up
```

`make local-up` initializes missing submodules at their pinned commits, creates a
private `.env` with separate random development credentials if none exists,
prepares broker tokens for every current app, validates Compose, and builds/starts
the stack with health checks. It also sets host user/group IDs for new dev images.
Existing `.env` files, database credentials and volumes are preserved. Run it again
after adding or updating apps; new broker tokens are prepared automatically.

The first build can take several minutes. Once ready, open <http://localhost:8080>
(or the port selected by `LOCAL_PORT`). For your first account, find the bootstrap
event with `docker compose logs access-gateway`, then follow the sign-in steps below.
`make local-auth` remains available to prepare credentials without starting containers.
See [local startup details](docs/development.md#run-the-complete-local-stack) for
manual startup, troubleshooting and the helper's isolated checks.

Chess is registered as the `services/chess/` submodule. Its intended remote and component
commits must be published before the parent pin can be cloned elsewhere, and its
image must be published before deployment. The local stack builds the checked-out
source. See the [Chess service reference](services/chess/docs/reference.md) and
[verification record](services/chess/docs/verification.md). At production cutover, move
the old RazChess route to its own hostname before routing the core Chess service.
See [Chess release preparation](infra/docs/operations.md#chess-cutover-and-rollback).

The main Compose stack includes a private chess bot worker with Stockfish and
Patricia for Chess's five relative difficulties. It runs one search at a time with 1.25 CPU / 512 MiB limits and a
bounded queue. `make local-up` generates `CHESS_BOT_TOKEN` for a new `.env`;
Chess and the worker receive the same value. Manual configurations need a separate
random token of at least 32 characters. See
[Chess bots](docs/development.md#chess-bots) for configuration and idle usage.

Sudoku uses the ordinary Gateway sign-in flow and a dedicated PostgreSQL
instance. See [Sudoku release preparation](infra/docs/operations.md#sudoku-release).

The broker defaults to scoped tokens. Development secrets are generated under
ignored `.local/broker-auth`; production keys stay in Swarm. The explicit legacy
Compose override needs no auth files; see [broker authentication](docs/database-broker-auth.md).

The stack uses HTTP on `*.localhost`. Modern browsers treat these as local
secure contexts, so passkeys work without certificates or trust installation.

Find the `bootstrap.token_created` log event and its `bootstrap_token` field.
Open the gateway, create your first administrator with that token and a passkey,
then sign in. The token is logged only once when generated.

| Local URL | Use |
| --- | --- |
| <http://localhost:8080> | Homepage: project links, configurable apps, and sign-in |
| <http://home.localhost:8080> | Signed-in Home: personal welcome, apps, and account-management links |
| <http://auth.localhost:8080> | Gateway: sign in, add users, and enroll devices |
| <http://whoami.localhost:8080> | Whoami: see the identity passed to a protected app |
| <http://files.localhost:8080> | Files: connect your S3 storage and add a directory |
| <http://notes.localhost:8080> | Notes: create notebooks on your S3 connections |
| <http://shared-notes.localhost:8080> | Public links created in Notes for notes, diagrams and whole books; the root returns 404 |
| <http://chess.localhost:8080> | Chess: create private matches, manage history and solve puzzles |
| <http://shared-chess.localhost:8080> | Guest playing/viewing links only; the root returns 404 |
| <http://planner.localhost:8080> | Planner: create boards and move Markdown cards by hand |
| <http://collections.localhost:8080> | Collections: typed records, schema editing and saved filtered tables |
| <http://watchtower.localhost:8080> | Watchtower: public JSON observations, change tracking and inbox |
| <http://devtools.localhost:8080> | Dev Tools: JSON, tokens, time, encoding, URLs, UUIDs, diff, hashes and DNS |
| <http://gomoku.localhost:8080> | Gomoku: custom boards, human/Rapfi games, history and puzzles |
| <http://shared-gomoku.localhost:8080> | Gomoku guest playing/viewing links only |
| <http://sudoku.localhost:8080> | Sudoku: generate a game or resume a saved game or puzzle |
| <http://logs.localhost:8080> | Dozzle: view container logs as an administrator |
| <http://shared-files.localhost:8080> | Public share host: open a link created in Files; the root returns 404 |

Use these exact hostnames: app cookies are shared across ports on the same host.
All services share port `8080`; `LOCAL_PORT` in `.env` changes it for every URL.
WSL2/VM host browsers need working loopback forwarding; see
[local troubleshooting](docs/development.md#host-browser-troubleshooting).

To try Files without cloud storage, follow the
[disposable S3 demo](docs/development.md#disposable-s3-demo). Stop the stack with
`docker compose down`; named volumes preserve accounts and configuration.

The local stack automatically recompiles Go source and embedded assets with Air.
See [automatic recompilation](docs/development.md#automatic-recompilation).

## Deploy or develop

For your first deployment from a new environment, follow the
[deployment cookbook](docs/deployment-cookbook.md), including Docker context,
broker TLS recovery and registry access. For server installation prerequisites,
see the [infra guide](infra/README.md).
For local configuration, service checks, and component updates, see
[development and maintenance](docs/development.md). Architecture and contributor
rules live in [AGENTS.md](AGENTS.md).

See [localization](docs/i18n/README.md) for browser language selection and
translation catalogs.

Reusable workflows for frontend mockups, production UI, new apps, local Compose
and Swarm maintenance are listed in [repository skills](AGENTS.md#repository-skills).

See the [brand assets](docs/brand/README.md) and
[frontend design mockups](docs/frontend-mockups.md) for the visual identity.

Planner implements the [reviewed board design](services/planner/docs/mockups/README.md)
in its own [submodule](services/planner/README.md). Local Compose serves it at
`http://planner.localhost:8080`; Swarm uses `PLANNER_IMAGE_TAG`. Component and infra
commits and the image must be published before publishing parent pins or deploying.

Notes is available at `http://notes.localhost:8080` in local Compose and
`https://notes.<DOMAIN>` in Swarm. Start the local `storage-demo` profile with
`S3_DEV_PASSWORD` set, then add connections and optionally encrypted notebooks in
Notes’ Storage page, just as in Files. See the
[Notes service guide](services/notes/README.md) for conditional saves, search, and recovery.

Signed-in Home is served at `home.razzie.cloud` (`home.localhost:8080` locally).
Direct sign-in redirects there; device and session management remains in Access
Gateway. App-initiated sign-in returns to the requested app. Both Home and the
public apex use the landing image and configured app list.

Gomoku is registered as the `services/gomoku/` submodule using
`https://github.com/razzie-cloud/gomoku.git`. Its component commit must be pushed
before publishing the parent pin so fresh clones can recover it; see
[the publication handoff](services/gomoku/docs/release.md).

Collections and Watchtower are registered as independent Git submodules with
Compose/Swarm integration. `make local-up` initializes their pinned commits and
prepares their broker tokens. Publish compatible images before deployment.

## Watchtower

[Watchtower](services/watchtower/README.md) extracts public JSON values, compares manual
observations and sends private inbox notifications. Use the Utilities card or
`watchtower.localhost` on the local port. Scheduling requires a reviewed private
Gateway eligibility contract before background work can be enabled.

Watchtower can append selected values to owner-approved Collections mappings during
manual runs. Local Compose enables the example pair; production remains opt-in.
See [the operations guide](infra/docs/operations.md#manual-watchtower-ingestion) for private HTTP
trust, history-bound retries, revocation and coordinated rollout/restore.

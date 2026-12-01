# Razzie Cloud

<img src="docs/brand/razzie-cloud-logo.png" width="96" alt="Razzie Cloud logo">

A self-hosted platform with shared passkey sign-in, database provisioning, and an
S3 file manager. This parent repository brings the services together for local
use and tracks their independent repositories as Git submodules.

| Repository | What it does |
| --- | --- |
| [access-gateway](access-gateway/README.md) | Passkey accounts, device enrollment, user management, and shared sign-in for protected apps |
| [database-broker](database-broker/README.md) | Provisions per-service PostgreSQL databases, Valkey databases, and NATS JetStream accounts |
| [files](files/README.md) | Browse, upload, and share S3 files, with optional rclone encryption |
| [notes](notes/README.md) | Markdown notes with user-managed S3 connections, optional rclone encryption, and search |
| [chess](chess/README.md) | Private guest/bot matches, permanent Sessions/Archive history and curated mate puzzles |
| [sudoku](sudoku/README.md) | Five random-game difficulties, saved attempts, and numbered puzzle collections |
| [landing](landing/README.md) | Public landing page and authenticated Home with personal welcome and app links |
| [infra](infra/README.md) | Deploys the platform with Docker Swarm and Caddy; includes optional NixOS host configuration |

Caddy checks app access with the gateway. Services ask the broker for a database
connection, then connect directly to their data stores. File contents stay in S3.

## Try it locally

You need Git with GitHub SSH access and Docker with the Compose plugin, using a
local Docker daemon. Go 1.27 prepares scoped development broker credentials with
`make local-auth`. Compose initializes the NATS identity on startup. Sudoku is
registered as the `sudoku/` submodule; publish its repository and pinned commit
before publishing the parent pin.

```sh
git clone --recurse-submodules git@github.com:razzie-cloud/.github.git razcloud
cd razcloud
cp .env.example .env
# Set POSTGRES_PASSWORD and VALKEY_PASSWORD to separate random hex values.
# Generate each with: openssl rand -hex 24
# Set CHESS_BOT_TOKEN separately with: openssl rand -hex 32
make local-auth
docker compose up --build -d
docker compose logs access-gateway
```

For an existing checkout, initialize missing components with
`git submodule update --init --recursive` after checking for local changes.

Chess is registered as the `chess/` submodule. Its intended remote and component
commits must be published before the parent pin can be cloned elsewhere, and its
image must be published before deployment. The local stack builds the checked-out
source. See the [Chess service reference](chess/docs/reference.md) and
[verification record](chess/docs/verification.md). At production cutover, move
the old RazChess route to its own hostname before routing the core Chess service.
See [Chess release preparation](infra/docs/operations.md#chess-cutover-and-rollback).

The main Compose stack includes a private chess bot worker with Stockfish and
Patricia for Chess's five relative difficulties. It runs one search at a time with 1.25 CPU / 512 MiB limits and a
bounded queue. Set `CHESS_BOT_TOKEN` to a random token of at least 32 characters
in `.env`; Chess and the worker receive the same value. See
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
| <http://chess.localhost:8080> | Chess: create private matches, manage history and solve puzzles |
| <http://shared-chess.localhost:8080> | Guest playing/viewing links only; the root returns 404 |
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

Notes is available at `http://notes.localhost:8080` in local Compose and
`https://notes.<DOMAIN>` in Swarm. Start the local `storage-demo` profile with
`S3_DEV_PASSWORD` set, then add connections and optionally encrypted notebooks in
Notes’ Storage page, just as in Files. See the
[Notes service guide](notes/README.md) for conditional saves, search, and recovery.

Signed-in Home is served at `home.razzie.cloud` (`home.localhost:8080` locally).
Direct sign-in redirects there; device and session management remains in Access
Gateway. App-initiated sign-in returns to the requested app. Both Home and the
public apex use the landing image and configured app list.

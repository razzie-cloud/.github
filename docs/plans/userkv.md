# Internal per-user key-value service

Status: proposed plan, 2026-12-15. No service implementation or deployment is
included. The proposed first version serves backend calls made during an active,
Gateway-authenticated user request.

## Purpose and boundaries

Create an independent `github.com/razzie-cloud/userkv` Go service and parent
submodule. Store durable, small JSON values under `(verified user UUID, key)` so
participating services can share preferences such as `global.theme` and
`global.language`. A username change must not change ownership.

Use the existing PostgreSQL platform, with a dedicated broker-managed
`postgres/userkv` instance. Use Go's HTTP/JSON packages, pgx, Goose and the
project's existing [go-paseto library](https://github.com/aidantwoods/go-paseto).
A separate KV server would still need a user-authorization API and would add
operations work without helping this small settings workload.

Keep the first version to single-key get, put and delete. Key enumeration,
batch operations, watches, background access, browser access, a settings UI and
migration of existing app settings are future work. Values are preferences;
credentials, access-control decisions and authoritative app records stay with
their existing owners.

## Authentication: an additive Gateway contract

The current Gateway signs `v4.public` assertions with a one-minute lifetime,
binding them to the destination app origin, method and URI. See
`services/access-gateway/internal/app/assertions.go` and
`services/files/internal/gatewayidentity/verifier.go`. An assertion for an app request
cannot pass unchanged as authorization for a different `userkv` request under
that contract.

Introduce a separate delegated token for `userkv`, preserving the existing app
assertions and all their checks:

1. Configure an exact allowlist of app origins permitted to receive a `userkv`
   token. Default to none. Gateway issues it only after the normal live-session
   and enabled-user checks succeed for an allowed app.
2. Return the additional token through `X-Auth-Request-UserKV-Token` in the
   forward-auth response. For opted-in apps, Caddy strips any client-supplied
   copy and copies only the Gateway-generated header to the backend. Never
   expose it in browser responses, browser storage or logs.
3. Use the existing rotating signing keys and public-key discovery endpoint.
   Claims are `iss`, `sub` (UUID), `aud: "urn:razzie-cloud:userkv"`, `iat`,
   `nbf`, `exp`, `purpose: "userkv"` and `client_origin` (the exact app origin).
   Lifetime is at most one minute. No username or admin role is needed.
4. The backend calls the private service using
   `Authorization: Bearer <userkv-token>`. `userkv` verifies signature, issuer,
   dedicated audience/purpose, all time claims, maximum lifetime, UUID and an
   operator-configured allowlist of client origins. The verified `sub` alone
   determines the owner; never accept an owner override in a header, URL or body.
5. Reuse the established bounded key-discovery/rotation behavior, with a separate
   verifier for the new token contract. Missing Gateway configuration is fatal;
   unsigned identity and expired discovery data never provide a fallback.

This is deliberately a short-lived bearer grant for multiple internal KV calls,
not an assertion bound to one method/URI. Every token holder can use that user's
KV until expiry. All opted-in services are trusted to read and write all of that
user's keys; key prefixes are naming conventions, not authorization boundaries.
Administrative status never grants access to another user's keys.

Logout or account disabling prevents new grants; an already issued grant can
remain valid for the rest of its one-minute lifetime. Immediate revocation would
require an online Gateway check and is outside this proposed first version.
Background jobs must not retain these tokens or manufacture user identities.

## API and value contract

Expose only the internal listener, conventionally `http://userkv:8080`.
No public hostname, Caddy route, browser cookies, CORS or homepage card is needed.

| Request | Successful result |
| --- | --- |
| `GET /v1/kv/{key}` | `200`, the stored JSON value and a strong `ETag`; `404` when absent |
| `PUT /v1/kv/{key}` with `If-None-Match: *` | Create only; `201` with the new `ETag` |
| `PUT /v1/kv/{key}` with `If-Match: "<etag>"` | Replace the whole value; `204` with the new `ETag` |
| `DELETE /v1/kv/{key}` with `If-Match: "<etag>"` | Delete/reset; `204` |

Writes accept only the [HTTP preconditions](https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1)
shown above. A version precondition must contain one strong ETag.

| Write condition | Result |
| --- | --- |
| Neither header present | `428` |
| Both headers, repeated fields, a tag list, a weak tag or malformed syntax | `400` |
| `If-Match: *`, any `If-None-Match` on DELETE or any `If-None-Match` other than `*` on PUT | `400` |
| Create when present, or replace/delete when absent or the tag differs | `412` |

On `412`, fetch the current value and resolve the conflict before retrying.
After an ambiguous network failure, read back before retrying a mutation.

Keys are case-sensitive ASCII matching `[a-z][a-z0-9._-]{0,127}`. Reject malformed
or noncanonical paths rather than normalizing different inputs into one key.
Dots are literal characters. Prefer one key per independent preference.

Before integrating the first consumer, create a shared-key registry in the
parent documentation. For each shared key, starting with `global.theme` and
`global.language`, record its meaning, JSON type, accepted values, default on
absence and compatibility rules for older readers. Consumers enforce these
semantics. UserKV treats values as opaque JSON.

PUT accepts exactly one UTF-8 JSON value with `Content-Type: application/json`.
JSON `null` is a stored value, distinct from absence. Bound the body before
validation, then check both `utf8.Valid` and `json.Valid` on the original bytes.
Store those bytes unchanged. GET writes them directly as `application/json`
without a JSON encoder, preserving surrounding whitespace, escape sequences
and numeric spelling byte for byte.

Proposed limits are 64 KiB per value, 256 keys and 1 MiB of stored JSON per
user. Count the full JSON body in bytes, including whitespace. Defer request
rate limiting and `429` responses until consumer traffic informs a budget.

Return stable machine error codes for invalid requests, failed preconditions,
invalid credentials (`401`), disallowed clients (`403`), oversized bodies
(`413`), quota conflicts (`409`) and unavailable dependencies (`503`). When
discovery fails, continue verifying with usable cached keys until expiry.
If verification cannot proceed because required discovery data is unavailable,
return `503`. A token with an unknown key after successful discovery gets
`401`. Return `Cache-Control: no-store` on all KV responses and never log
tokens or values.

## Persistence and consistency

Use a single table with `owner_id uuid`, `key text`, `value json NOT NULL`,
`version uuid NOT NULL` and `updated_at timestamptz NOT NULL`, with primary key
`(owner_id, key)` and database constraints for key/value limits.

PostgreSQL's [`json` type preserves the input representation](https://www.postgresql.org/docs/17/datatype-json.html),
which fits opaque values and preserves exact round trips. No query or index
inside a value is needed. Handle values as raw JSON throughout the Go path.

Scope every query to the verified owner UUID. All replicas follow the same
mutation sequence for PUT and DELETE.

1. Begin a [READ COMMITTED transaction](https://www.postgresql.org/docs/17/transaction-iso.html#XACT-READ-COMMITTED).
2. Acquire the per-user transaction advisory lock in a standalone SQL statement.
3. After the lock returns, read the current version and usage in subsequent
   statements so their snapshots include commits made while waiting. Check the
   precondition first. For PUT, compute the resulting key count and byte total,
   subtracting the old value's byte length on replacement. Reject over-quota
   writes before changing any row.
4. Apply the mutation and commit before reporting success. Roll back on failure.
   Generate a fresh random version for every PUT, including recreation after
   deletion, so an old ETag cannot match a recreated key.

GET reads committed PostgreSQL data directly; there is no replica-local settings
cache or invalidation bus in the first version.

Use append-only Goose migrations with the existing replica-safe startup lock
pattern. Back up the entire database and test restore. User UUIDs remain external
identifiers, with no cross-database foreign key or access to Gateway tables.
Data has no TTL. Account disabling retains preferences; future permanent account
deletion needs an explicit coordinated cleanup design.

## Integration and operations

- **New component** — Follow the internal API layout of `database-broker` and the
  PostgreSQL/migration patterns of `planner`, using the actual project Go
  toolchain. Include config validation, bounded startup, HTTP timeouts, graceful
  shutdown, quiet structured logging and a non-root container image.
- **Dependencies** — Support `SERVICE_PORT`, required `ACCESS_GATEWAY_URL`, client
  allowlist, direct `POSTGRES_URI`/password-file configuration and
  `POSTGRES_URI_FROM` with `BROKER_TOKEN_FILE`/`BROKER_CA_FILE`. Provision only the
  dedicated `postgres/userkv` grant. No additional cache or queue is required.
- **Health** — Serve private GET/HEAD probes. Keep `/healthz` independent of
  dependencies. A bounded background monitor checks PostgreSQL and refreshes
  Gateway discovery before expiry, even without KV traffic. Retry failed
  refreshes with bounded backoff without extending cached validity. Serve
  `/readyz` from cached results only. Require a recent successful database
  check, unexpired discovery data and a currently usable key. Keep refreshing
  while unready so recovery needs no incoming requests. Never probe the broker
  provisioning API.
- **Parent Compose** — Add the submodule/service, scoped broker policy/token,
  private network connectivity, Air workflow and any explicit legacy-none
  override. Ensure `make local-up` prepares prerequisites before containers
  start and preserves existing credentials/volumes.
- **Gateway/ingress** — Add optional token issuance, configuration, stripping and
  copying of the new header in local and Swarm app routes. Keep all existing app
  assertion verification and disabled-user behavior intact.
- **Swarm** — Add the private service, scoped broker secret and `USERKV_IMAGE_TAG`
  configuration/release selection. Two stateless replicas share PostgreSQL.
  Publish no host ports or public route.
- **Consumers** — Document a small backend HTTP integration using the delegated
  token, short request deadlines and explicit error handling. A missing setting
  uses the consumer's default; unavailability must not be mistaken for absence
  or cause a default to overwrite saved data. Caching/default behavior belongs
  to each future consumer and must be stated when it integrates.

## Delivery order and acceptance

1. Agree on the backend-only grant contract and shared trust model. Record token
   fixtures and API examples before implementing either side.
2. Build the independent `userkv` repository with persistence, API, key discovery,
   token verification and container/CI checks against synthetic signed fixtures.
3. Add optional Gateway issuance and ingress header handling. Verify existing app
   assertion fixtures still pass and opt-out behavior remains compatible.
4. Wire private Compose/Swarm configuration and broker preparation. Test one
   complete call from an opted-in backend using a real Gateway-issued grant,
   without yet changing existing app settings behavior.
5. Document the contract, operational procedures and completed verification.
   Release Gateway/header support before enabling consumers. Publish component
   commits/images before parent pins or image selections; push and deployment
   require separate explicit requests.

Acceptance tests cover the following cases.

- Verify cross-user isolation, account rename, blocked issuance for disabled
  users and unchanged app assertions. Reject forged, duplicate, malformed and
  expired tokens, invalid UUIDs and incorrect purpose, audience, issuer or client.
- Rotate keys and leave a replica idle through multiple discovery lifetimes.
  Simulate an outage before and after cache expiry. Verify continued service
  with usable keys, loss of readiness at expiry, distinct `401` and `503`
  responses and automatic recovery without KV requests.
- Exercise every write condition in the tables, including stale ETags after
  delete/recreate. Verify rejected requests leave the stored bytes and version
  unchanged.
- Compare PUT and GET bodies byte for byte for all JSON types, including
  `null`, large numbers, exponent notation, escapes and surrounding whitespace.
  Reject invalid UTF-8, multiple values and oversized bodies.
- Race creates, replacements and deletes across two replicas. With room for
  only one more key, make two writers contend for different keys under the
  same owner. Repeat at the byte limit. Verify the waiting writer sees the
  first commit and receives `409`. Test growing and shrinking replacements.
- Verify persistence across restart and restore a full backup.

Run module build, vet, full and race tests with disposable loopback PostgreSQL;
build the image; validate Compose and Swarm without deploying; and run isolated
first-run preparation fixtures (`go test scripts/local-up.go scripts/local-up_test.go`).
There is no UI/localization change in this phase. Any later settings UI must add
English/Hungarian copy and the required language/theme/viewport verification.

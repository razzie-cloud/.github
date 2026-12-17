# Cross-app ingestion acceptance

This independent test module coordinates production Watchtower and Collections
handlers. Both owning repositories provide test-only signed loopback fixtures;
all database state lives in new disposable schemas. The fixtures alternate
independent database pools and inject a price response, never a public feed.

From this directory:

```sh
TEST_DATABASE_URL=postgres://fixture:fixture@127.0.0.1:55439/fixture?sslmode=disable \
CHROMIUM_EXECUTABLE_PATH=/path/to/chromium \
INGEST_SCREENSHOTS=/tmp/ingestion-screenshots go test -race ./...
```

Use your own disposable loopback database. No running stack, real account or
credentials are needed. Initialize both source submodules with
`git submodule update --init --recursive` from the parent checkout first.

The trace pairs/maps price, currency and UTC observation time, rejects an expired
assertion, sends with a fresh assertion, commits a second append while losing its
response, and retries identical bytes without another fetch or duplicate record.
It checks the private unauthenticated boundary, fragment erasure, absence of
credentials from browser markup, explicit cancellation, draft protection and
refresh recovery. It captures approval, monitor and Connections at 320, 390, 768
and 1440 pixels in English/Hungarian and both themes, with geometry/CSP checks.
Component suites cover expiry, proof/source/owner mismatch, consumed codes,
activation replay, stale replacement, pause/resume/schema/revocation, precision,
quota rollback, record-deletion replay, queue capacity and history cleanup.

The fixture ages retry metadata/ordinary receipts rather than waiting a real day.
It does not establish live Gateway SSO/callback/sign-out, Docker proxy reachability,
production DNS/TLS, transport confidentiality or operational backup/restore.

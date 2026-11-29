# Database Broker localization plan

The broker is an internal HTTP API with operator commands and no browser
templates. The initial localization rollout belongs at its consuming
services' UI boundaries. The broker can participate with stable failure
classification if a consumer needs more detail than its current status code.

## Implementation order

1. Inventory the client-facing contract in `internal/router/router.go` and
   `internal/router/controller.go`. Preserve GET instance/list JSON,
   the `text/uri-list` endpoint, status codes, no-store headers and current
   JSON `error` values. Localized messages presented by consumers should
   describe the failed operation without incorporating backend text, token
   queries, instance credentials, or database URIs.
2. If the consuming UI needs to distinguish failures with the same status,
   coordinate an additive machine code with its clients. Derive it from
   domain errors in `internal/broker/` and explicit authorization outcomes
   in `controller.go`. Use the code only as an input to the consuming app's
   English-key catalog. Cover invalid names and unknown adapters where
   actionable, and keep the broker's existing generic response for
   unexpected backend failures.
3. Keep liveness/readiness in `internal/health/`, structured logging in
   `internal/logging/`, and `cmd/broker-token` and `cmd/broker-start` as
   operator surfaces. If operator localization is requested later, use the
   [shared catalog conventions](README.md) for interactive help and
   display-only diagnostics. Preserve command names, flags, environment
   variables, output consumed by automation, and log event keys.

## Acceptance

- Reuse `internal/router/router_test.go`, `auth_test.go` and
   `health_test.go` to verify compatibility and redaction. If adding a
   machine code, check that an `Accept-Language` header has no effect on
   existing bodies, and check that the consuming UI falls back safely when a
   legacy broker omits the code.
- Run the broker build, vet and unit tests in its module. Run adapter
   integrations only if adapter behavior changes and only against local
   disposable backends. Use health probes or mocked handlers for smoke
   checks, because instance and URI lookups can provision resources.

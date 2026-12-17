# Integrating services with Caddy static asset caching

Use this guide when adding a service's bundled frontend files to the existing
Caddy cache. Public asset requests go directly to the service on a miss and are
served from Caddy's disk cache on a fresh hit. Application pages, APIs, user
content and capability links keep their existing authentication and routing.
Services with no separate frontend files need no cache route.

The shared implementation lives in
[`infra/caddy/static-assets.caddy`](../infra/caddy/static-assets.caddy).
Both local Compose and Swarm run Caddy Docker Proxy using the custom image built
from [`infra/caddy/Dockerfile`](../infra/caddy/Dockerfile). Routes come from
service labels; there is no parent Caddyfile to edit.

## 1. Define the asset boundary

Inventory the files in the service's actual build or selected image. Use a
dedicated static-only prefix such as `/static/*`, or an exact list of paths if
the service mixes static files with other routes. Include only bundled bytes
that are identical for every visitor. Exclude HTML shells, configuration,
generated responses, uploads, downloads, previews, streams and session routes.
An extension such as `.js` alone does not establish that a response is public.

Choose the shared snippet that matches the service:

| Service behavior | Snippet | Existing example |
| --- | --- | --- |
| First-party public assets with application-owned cache headers | `public_asset_proxy` | [Files labels](../docker-compose.yml), [Planner handler](../services/planner/internal/web/static.go) |
| Reviewed third-party public build files needing proxy-owned cache headers | `public_packaged_asset_proxy` | [Public extra stacks](../infra/extra/) |
| Reviewed Dozzle build files requiring a current admin check on every request | `dozzle_asset_proxy`, after admin forward auth | [Dozzle labels](../infra/docker-stack.yml) |

Making bundled assets public is an application contract as well as a proxy
change. A brand new service should support this from its first release. If
enrolling an existing service, make its asset handler work without identity
before enabling the public proxy branch.

## 2. Implement the first-party asset handler

Follow the existing [Planner routing](../services/planner/internal/app/app.go) and
[static file handler](../services/planner/internal/web/static.go), or
[Gateway's response-status wrapper](../services/access-gateway/internal/app/static.go)
when cache headers need to be applied after the file server selects a status.

- Validate the request host first. Dispatch the asset prefix before signed
  identity verification, session lookup, language selection and application
  routing. Use the same handler on each explicitly supported public/share host.
- Accept `GET` and `HEAD`. Resolve the path within the embedded static filesystem,
  validate it, and serve regular files only. Reject directory listings, missing
  files and invalid paths without falling through to an HTML or app handler.
- Default responses to `Cache-Control: no-store`. For complete successful asset
  responses without a `Range` header or query string, emit
  `Cache-Control: public, max-age=60, s-maxage=300`. Preserve content types,
  validators and security headers. Do not opt errors, redirects, partial
  responses or cookie-bearing responses into caching.
- Keep bytes and headers independent of cookies, authorization and gateway
  identity. No `Set-Cookie` or user-specific data belongs in these responses.
  If representation negotiation is necessary, emit the corresponding `Vary`
  header and test each variant.

`public_asset_proxy` trusts the application's HTTP cache policy; it does not
add the packaged-file content-type filter. Its narrow path matcher and the
handler's response policy must agree. Add handler tests for anonymous assets,
host rejection, methods, missing files, directories, queries and ranges, while
confirming application routes still require verified identity.

## 3. Add matching Compose and Swarm labels

Add labels under the service's `labels` in the parent
[`docker-compose.yml`](../docker-compose.yml). In
[`infra/docker-stack.yml`](../infra/docker-stack.yml), put the equivalent labels
under `deploy.labels`. For a public extra, use its owning `infra/extra/*.yml`.
The service must join the proxy's `web` network and use its private HTTP port.

This example matches the existing Files pattern for a first-party authenticated
app called `example` on port 8080:

```yaml
labels:
  caddy: http://example.localhost:${LOCAL_PORT:-8080}
  caddy.@assets.method: GET HEAD
  caddy.@assets.path: /static/*
  caddy.route.0_route: "@assets"
  caddy.route.0_route.import: "public_asset_proxy {{upstreams 8080}}"
  caddy.route.1_request_header: -X-Auth-Request-User
  caddy.route.2_request_header: -X-Auth-Request-Name
  caddy.route.3_request_header: -X-Auth-Request-Token
  caddy.route.4_forward_auth: access-gateway:8080
  caddy.route.4_forward_auth.uri: /forward_auth
  caddy.route.4_forward_auth.copy_headers: X-Auth-Request-User X-Auth-Request-Name X-Auth-Request-Token
  caddy.route.5_reverse_proxy: "{{upstreams 8080}}"
```

For Swarm, nest this block under `deploy` and change `caddy` to
`example.${DOMAIN:-razzie.cloud}`. Keep the numbered `route` ordering: the public
asset branch terminates at its reverse proxy; everything else strips untrusted
identity, performs forward auth, copies verified headers and proxies normally.
`public_asset_proxy` itself removes incoming `X-Auth-Request-*`, `Remote-*`,
`Cookie` and `Authorization` before cache lookup and origin access.

Keep `/_auth/callback` and all management paths in the authenticated branch.
Configure the app's public origin, gateway origin allowlist and signed identity
verification through the normal service integration. Caching does not replace
those requirements.

For multiple hostnames, define each host's asset matcher and branch explicitly
using `caddy_1`, `caddy_2`, etc. Keep shared hosts' existing capability allowlists,
identity stripping and final 404 fallback. Only the bundled asset branch gets
the cache snippet; capability requests must retain their own cookies and checks.

### Third-party bundles and authorization

For third-party images, review the actual asset paths and responses at the
selected image tag. Follow the extras' path allowlists and image-tag expression
guards, so an unreviewed upgrade stops using the cache branch. Recheck the
inventory and guard together on every upgrade.

`public_packaged_asset_proxy` strips credentials and delegates to
`packaged_asset_proxy`. That snippet supplies the internal public cache policy
only for status 200 without `Set-Cookie` and with an allowed CSS, JavaScript,
image, font, audio or WebAssembly content type. It sends `Cache-Control: no-store`
to the client through a deferred header. This filter supplements the reviewed
path matcher; it does not make arbitrary responses safe to cache.

If assets require authorization, put that check before cache lookup on every
request. Dozzle's route strips untrusted identity, runs `/forward_auth/admin`,
copies verified identity, then invokes `dozzle_asset_proxy` for reviewed build
files. That snippet retains verified user/name headers for origin misses,
removes cookies, authorization and the assertion token, and sends
`Cache-Control: private, no-store` to clients. A warm cache must still deny a
non-admin. Reuse this pattern only when bytes and relevant headers are identical
for all authorized users, and preserve the new service's own authorization
requirements.

## 4. Use the existing cache policy and storage

The shared snippets already define these limits:

| Setting | Behavior |
| --- | --- |
| `asset_cache_disk` | Cache eligible GETs; default response policy is `no-store` |
| Request bypass | HEAD, any query string and any `Range` header go to the asset upstream |
| Lifetime | Five-minute shared TTL; first-party mutable assets advertise one-minute browser freshness |
| Response size | Maximum cacheable body is 4 MiB |
| Isolation | Original host remains in the key; representation variants use `Vary` |
| `asset_cache_off` | Direct asset proxying with client `Cache-Control: no-store` |

HEAD belongs in the public route matcher even though it bypasses storage, so
anonymous HEAD and GET use the same asset handler. Query and range requests
also remain on the asset branch; bypassing the cache does not send them through
gateway auth.

Compose defaults to `asset_cache_off` so Air rebuilds appear on reload. Enable
`CADDY_STATIC_CACHE_POLICY=asset_cache_disk` in local `.env` and recreate Caddy
when testing caching. Its disposable store is `.local/caddy-cache`, mounted at
`/cache`; Badger writes under `/cache/badger`.

Swarm defaults to disk caching and uses the node-local `caddy_cache` volume.
`CADDY_CACHE_DIR` can select an absolute writable path on a quota-managed
filesystem instead. The default volume has no separate disk quota. Keep one
Caddy writer per cache, stop-first replacement, and room for Badger compaction.
A new service reuses this store and image; it needs no cache volume of its own.
See [Swarm operations](../infra/docs/operations.md#static-asset-caching) for image
selection and storage recovery.

Keep mutable asset URLs on the existing short lifetime. Longer immutable
lifetimes require content-hashed URLs and a release strategy that serves old
hashes during mixed replicas and rollback. Query-string versioning bypasses the
current cache.

## 5. Verify the integration

Validate configuration without deployment:

```sh
docker compose --env-file .env.example config --quiet
docker compose --env-file .env.example --profile storage-demo config --quiet
docker compose --env-file .env.example -f docker-compose.yml -f docker-compose.none.yml config --quiet
make config
make config-extra
```

The Swarm targets use selected settings in ignored `infra/.env`; do not overwrite
operator configuration to run these checks. Inspect generated Caddy routes and
adapted JSON, since valid YAML alone does not prove auth/cache ordering.

On a running local stack, export the generated configuration and run the
counted loopback regression with a matching custom Caddy binary:

```sh
docker compose exec -T caddy cat /config/caddy/Caddyfile.autosave > /tmp/razcloud-routes.caddy
python3 scripts/test-caddy-assets.py /path/to/custom/caddy /tmp/razcloud-routes.caddy
```

[`scripts/test-caddy-assets.py`](../scripts/test-caddy-assets.py) substitutes
disposable upstreams and cache storage. When adding a host, extend its
`PUBLIC_HOSTS`, asset-path selection and protected/share-route checks as
applicable; the existing host list does not automatically cover a new service.
For a service with a different port, update the upstream substitution too.
This regression checks proxy behavior; separately test the real asset handler.

Before enabling the new route in production, verify:

- Two identical ordinary GETs from an empty cache return identical bytes, with
  a `Cache-Status` hit on the second and only one app call. Public assets make
  zero gateway calls; protected cached assets still authorize every request.
- Same-path files on different hosts and encoding variants stay distinct.
  HEAD, conditionals, queries and ranges behave correctly. Missing files,
  invalid paths, redirects, errors, HTML fallbacks and cookie-bearing responses
  cannot populate an inappropriate entry.
- Anonymous and spoofed identity requests cannot reach protected pages, APIs or
  callbacks with the cache warm. Test signed-in and revoked sessions, share
  flows and any admin-only paths. Check the real frontend's assets and CSP.
- Expiry, config reload, restart with the same store and cache-disabled routing
  work. Run the affected service's documented build, vet and test checks.

## Release and rollback

Publish the service image with its public asset handler before enabling the
gateway-free route. Complete replacement of older replicas that require asset
identity first. If introducing a new shared snippet, publish the custom Caddy
image and roll out core Caddy before deploying labels that import it.

To bypass caching, set `CADDY_STATIC_CACHE_POLICY=asset_cache_off` and recreate
local Caddy or redeploy core through the normal authorized workflow. Public
asset proxying continues. Before rolling back to a service image that requires
asset identity, restore its authenticated asset routing first.

For a bad asset release, switch to a fresh cache directory on every ingress
node. Stop the writer before removing an old cache directory. Preserve Caddy's
TLS `/data` and configuration `/config` volumes. Already fresh first-party
browser entries can remain for the one-minute client TTL.

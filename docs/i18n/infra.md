# Infrastructure and ingress localization plan

Follow the [shared guidelines](README.md). Each application owns its
catalogs and language selection. The initial application rollouts can ship
with embedded catalogs and the current ingress configuration.

## Implementation order

1. Trace the local [Caddyfile](../../Caddyfile) and Swarm
   [site labels](../../infra/docker-stack.yml) during integration. Confirm
   the browser's `Accept-Language` reaches app routes and Gateway's
   forward-auth request. Confirm `Content-Language` and suitable `Vary`
   survive on app HTML, fragments and Gateway denial pages. Keep original
   host/URI routing, the identity-strip and verified-header-copy ordering,
   and callback protection. Locale selection is display state and carries
   no authorization.
2. Verify browser language negotiation on the apex, Home, Gateway, each
   signed-in app, and the public Files and Chess hosts. Preserve the route
   allowlists and their fallback 404s. A future proxy-level error page
   should preserve upstream status, method behavior, and cache policy.
3. Dozzle, whoami and the extras in `infra/extra/` ship their own user
   interfaces. Use upstream language settings if a deployment needs them.
   Gateway's administrator-denial response on Dozzle is Gateway copy.
   Stockfish, databases and broker discovery stay on private service
   contracts. Keep operator script output and readiness/health checks
   suitable for automation. Landing's deployed app descriptions are handled
   in the [Landing plan](landing.md).
4. If a unified preference is needed later, design it for the actual
   hostname layout in local and production environments. Keep locale state
   distinct from the existing host-bound session and identity state. Review
   any new domain cookie or cross-origin redirect in both environments
   before relying on it. Embedded catalogs follow ordinary service
   releases without new secrets, volumes, or proxy assets.

## Acceptance

- Check local Compose routing for a signed-out sign-in, SSO into Home and
   one protected app, localized denial at the Logs host, a valid Files
   share, and Chess guest and viewer links. Confirm wrong-host and
   disallowed-path responses preserve the existing boundaries.
- If deployment configuration changes, validate both parent Compose and
   Swarm configuration offline, then inspect the generated routes. Keep
   live deployment out of localization verification.

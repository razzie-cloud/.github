# Access Gateway localization plan

Follow the [shared guidelines](README.md). Gateway owns the sign-in,
registration and account experience as well as authorization errors displayed
through ingress on other app hosts.

## Implementation order

1. Load the embedded catalogs at startup. Select the locale before the HTTP
   checks in `internal/app/security.go` can emit browser errors. Attach the
   translator to `viewData` in both `Server.render` in `internal/app/ui.go`
   and `Server.writeError` in `internal/app/errors.go`. Apply the locale to
   the `page` and `error-page` document roots and to all HTML responses.
2. Translate full pages and named fragments in
   `internal/web/templates.html`. Cover signed-out landing and bootstrap,
   existing-account enrollment and one-time login, new-account invitations,
   account and administrator navigation, device/session/user tables, link
   results, and dialogs. Include ARIA labels, confirmation attributes and
   fallback controls that HTMX can swap independently. Preserve form values,
   request fields, focus restoration, and the account and cloud-logo
   out-of-band swaps.
3. Audit view construction in `ui.go` and `activity.go`. Use source messages
   for notice text and synthetic device labels such as “Unknown device” and
   “One-time link login”. Keep actual device and account names as data.
   The legacy “Unnamed device” value is stored as a name and is
   indistinguishable from a user-chosen name. A future synthetic fallback would
   need its own explicit representation. Pass timestamps as values to the
   view if localizing link expiry and session dates. Keep the displayed time
   zone clear and preserve stored time values.
4. Translate the safe `errorPageFor` label, title, message and hint after
   classifying the original failure. Translate the displayed messages for
   `/ui/*` fragments and the last-resort rendering error too. Preserve
   content negotiation, the existing JSON `error` strings, status and HEAD
   behavior, `Retry-After`, `Allow`, and the fragment's retargeting. Use the
   existing script-free full-page error CSP and absolute configured asset
   URLs for pages the proxy can display on an app origin.
5. Give `internal/web/static/app.js` catalog strings through escaped data on
   the gateway shell and swappable controls. Cover clipboard feedback,
   enrollment prompts, passkey retries, HTMX/network errors, and the
   count-dependent session-removal dialog. The passkey bridge explicitly
   requests legacy JSON. Map its known API errors and browser exception types
   to safe UI messages, with a generic fallback for unexpected errors. Keep
   the WebAuthn payload, credential filtering, and authorization flows intact.
6. Use `Accept-Language` on the Gateway host and on forwarded HTML errors
   displayed on application hosts. Keep the pending flow and its validated
   return destination on `/auth/authorize`. The enrollment script reads
   the capability from the fragment and removes it from history.

## Acceptance

- Extend `internal/app/errors_test.go` to cover English fallback, localized
  full pages and HTMX error fragments, legacy JSON with the same language
  header, and HEAD. Reuse `forward_auth_test.go` for unauthenticated redirects,
  pending return destinations, and the admin-only denial.
- Exercise the existing `tests/passkey-flow.html` browser bridge fixture in
  both languages, then run the Chromium virtual-authenticator checks in the
  service guide. Include bootstrap, an invitation, one-time link login,
  canceled sign-in after enrollment, and user/device/session administration.
  Confirm the locale persists through the appropriate fragment swaps and
  compare keyboard and responsive behavior in both themes.
- Run the Gateway build, vet and test suites. Use disposable PostgreSQL and
  Redis for the service's integration and race checks.

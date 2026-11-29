# Landing localization plan

Follow the [shared guidelines](README.md). Landing is the public apex and the
signed-in Home service, with separate render paths behind the same listener
in `PAGE_MODE=both`.

## Implementation order

1. Embed the catalogs alongside `index.html` in `main.go`. Parse the
   template at startup and pre-render an immutable public HTML buffer for
   each supported locale using the loaded runtime configuration. In
   `newIdentityHandler`, select that buffer for public requests and render
   signed-in Home per request using the translator and the verified account
   details. Preserve original-host dispatch in `newHostHandler`, standalone
   modes, and the private probe contract.
2. Translate `index.html` document language, title, description, Open Graph
   copy, hero, navigation, app cards, accessibility text and footer. Use a
   complete welcome message with the username as a parameter. Review the
   English sentence breaks and hero emphasis so languages can order the
   text naturally. Keep the logo, app URLs, host labels, anchors and brand
   names as data. Localize the Home HTML render failure and explicit
   identity-required response if shown to visitors.
3. The optional `APPS_CONFIG_FILE` supplies card names and descriptions for
   both pages. Resolve platform-supplied English display strings through the
   same catalog, falling back to the exact configured text for custom apps.
   Use the examples in `apps.example.json` and the deployed list in
   `infra/landing-apps.json` as the initial inventory. Keep the current JSON
   schema, URL and icon validation, mount path, and asset allowlist. If
   operators later need translations for custom copy, an optional localized
   field can be added to the strict config loader with an English fallback.
4. Set `Content-Language` and add `Accept-Language` to `Vary` on localized
   responses. Preserve public revalidation and Home's `no-store` policy and
   signed request URI.
5. Use the browser header on the public apex and the Home host. Preserve
   the existing sign-in link to Home, canonical URL, and app destinations.

## Acceptance

- Extend `main_test.go` for locale-specific startup HTML, headings and
   metadata, both configured and unknown app text, missing translation
   fallback, GET/HEAD, cache variation and unchanged probes.
- Extend `hosts_test.go` and `home_test.go` to cover the apex and Home paths,
   signed username escaping, admin text, Home `no-store`, and rejection of
   unsigned identities. Verify public-to-Home SSO and the devices link
   through the local proxy. Check Home tile anchors, focus cues, and longer
   text on desktop and mobile in both themes.
- Run the Landing build, vet and race suites and the image build when a
   local daemon is available.

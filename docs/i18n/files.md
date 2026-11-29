# Files localization plan

Use a Files-owned catalog for the management UI and public share UI, with
English fallback. Use the same wording for connection settings on both sides
of a dialog swap. [Shared guidelines](README.md)

## Implementation

1. **Resolve locale before dispatching browser routes.** Files initializes its
   templates in `app.New` from `web.Assets`. Load embedded catalogs at
   startup. In `Server.Handler`, make the request translator available after
   the health probe branch and before choosing management or
   `SHARE_ORIGIN` dispatch. Set language and content type before committing
   localized responses, including error responses and HEAD. Negotiate from
   `Accept-Language` on management and public share hosts.
   [Server](../../files/internal/app/app.go) · [Embedded assets](../../files/internal/web/web.go)
2. **Cover every render path.** Attach the translator to `view` for `page`,
   `content`, `connection-dialog`, and `file-action-form` in `Server.render`.
   Use the same executor to set the locale on the retargeted
   `file-action-error` and `connection-error` fragments in `failView`, and
   cover the `folder-children` and `folder-created` fragments in
   `file_actions.go`. The latter currently renders a bare `folderNode`.
   Give that fragment request-local template data carrying the folder ID
   and path. Localize `documentView` and the independent HTML document in
   `serveDocument`, retaining its script-free preview sandbox. Cover empty/first-use pages, directory
   listings and configuration, connection dialogs, file actions, share
   management and the public password/error/listing views in
   `templates.html`. Give breadcrumbs
   a stable style hook where CSS currently matches the English aria-label.
   [File actions](../../files/internal/app/file_actions.go) · [Document preview](../../files/internal/app/document.go) · [Templates](../../files/internal/web/templates.html)
3. **Distinguish content from display text.** Translate whole listing summaries
   in `view.EntrySummary`, including plural counts and the paginated variant.
   Translate `fileLabel`'s display descriptions with extension placeholders
   where needed. Keep `mediaKind` and `castType` as routing and player values.
   Format sizes, upload counts and share expiration for display with the
   selected locale while keeping machine timestamps and byte counts exact.
   A public share currently uses `view.Message` for the shared file or
   directory name. Separate that value from localizable feedback or
   translate only marked messages at their known call sites. Keep names,
   breadcrumbs derived from paths, S3 locations, connection values, recovery
   data and previewed text/Markdown as supplied.
4. **Localize classified failures.** Map errors in `failView` and explicit
   browser messages in `app.go`, `shares.go`,
   `file_actions.go` and `document.go` to catalog entries. Audit the
   `failView` fallback that currently uses `e.Error()` for some 4xx responses.
   Give expected validation errors explicit, safe messages and use a generic
   message for unclassified failures. Preserve partial upload counts and the
   move failure that tells the user both copies may exist. Translate
   invalid-password and rate-limit feedback without changing share lookup,
   session cookies, expiration checks, rate limits or capability scope.
   [Shares](../../files/internal/app/shares.go)
5. **Update browser feedback.** Use template data or an embedded locale
   dictionary for `app.js` (preview positions and errors),
   `file-actions.js` (move explanations, lazy folder loading, confirmations),
   `storage-connections.js` (validation and storage-path help), and
   `cast.js` / `cast-controller.js` (session state, controls, expiry, receiver
   and cleanup feedback). Keep message lookup at display time or inject a
   translator into the Cast controller so its fake-SDK tests can exercise
   normal transitions. Preserve Cast JSON fields, playback modes, safe status
   mapping, ticket expiry, media range/CORS behavior and external SDK loading.
   The Default Media Receiver and device picker provide their own UI.

## Acceptance

- Check English fallback and a translated locale on the management shell,
  nested folder listing, connection dialog, retargeted form error and lazy
  move tree. Verify that folder selection, return URLs, dialog drafts, and
  partial-copy feedback survive errors and HTMX swaps.
- Repeat public folder navigation and password unlock, including wrong
  password and expired shares. Check localized document-preview errors in
  their sandbox, same-origin PDFs, unchanged raw downloads and byte ranges,
  and the absence of management elements on the shared host. Check browser
  language negotiation on both hosts.
- Exercise upload progress, preview previous/next counters, read-only
  states, keyboard navigation and both themes at desktop and mobile widths.
  Use Cast stubs to check localized status changes and cleanup. Record
  hardware and live receiver verification separately.
- Run `go build ./...`, `go vet ./...`, `go test ./...` and
  `go test -race ./...` in Files. Extend the existing frontend, navigation,
  native forms, share, document and Cast checks where appropriate. Set
  `CHROMIUM_EXECUTABLE_PATH` for browser tests and use a disposable loopback
  `TEST_DATABASE_URL` for integration tests that need PostgreSQL.

# Notes localization plan

Keep a Notes-owned catalog for the authenticated frontend. Use Files terminology
for shared connection concepts and retain Notes-specific copy for notebooks,
Markdown and attachment workflows. [Shared guidelines](README.md)

## Implementation

1. **Resolve locale before notebook selection.** Load catalogs alongside the
   templates parsed in `app.New` from `web.Templates`. Select the translator
   for browser requests in `App.Handler`, making it available in downstream
   handlers and in notebook-scoped app copies. Set headers before status on
   translated representations. Preserve health responses, signed identity and
   POST Origin checks. Use the browser header to select the locale
   independently of the saved default notebook.
   [Server](../../notes/internal/app/app.go) · [Embedded assets](../../notes/internal/web/web.go)
2. **Cover the shell and direct fragments.** Attach the request translator to
   `View` in `App.render`, and use the same execution helper for the
   connection dialog/error, notebook dialog/error/default feedback in
   `settings.go` and attachment confirmation/error in `attachment_browser.go`.
   Cover first-use setup, library/search, tags, note reader/editor, connection
   and notebook settings, and the attachment list including orphan states in
   `templates.html`. Keep current
   notebook, counts, title and active sidebar synchronized when HTMX extracts
   `#app-layout`. Move CSS and JS selectors that match English
   `aria-label` values such as `breadcrumb` or `Current notebook` onto
   stable hooks before translating the labels. Check breadcrumb styling after
   the change.
   [Settings](../../notes/internal/app/settings.go) · [Attachment browser](../../notes/internal/app/attachment_browser.go) · [Templates](../../notes/internal/web/templates.html)
3. **Translate application text and display formatting.** Handle counts,
   sizes, positional messages and editor action/status copy in whole phrases.
   Keep user titles, tags, filenames, Markdown, search terms and front matter
   as supplied. Use the translator only for known message keys because
   `View.Title` can carry a note title as well as a page title. Keep the same
   separation in the browser when it updates `document.title` after creating
   a note. Keep `category=all|orphaned`, notebook IDs, URL fields, on-disk
   names, search configuration, and raw timestamps as machine values.
4. **Translate the UI error boundary.** Localize `App.fail` for browser routes
   and the direct settings/attachment messages, preserving status and
   retargeted response behavior. For `/save`, translate the safe error shown
   both in native HTML and the existing browser JSON `message` field from
   `saveResponse`. Map controlled Markdown validation failures from
   `index.Parse` to catalog text
   before exposing them in the editor. Preserve the distinct conflict,
   read-only, unsupported conditional-write and transient failure messages,
   and never substitute raw S3 or database errors. Preserve
   `/v1/*` response contracts, including the admin status vocabulary and
   payloads consumed by the upload client. The editor can localize upload
   errors from HTTP status and operation, as it already classifies them.
   [Markdown validation](../../notes/internal/index/markdown.go)
5. **Update browser-generated copy.** In `static/app.js`, localize draft
   prompts, saving/preview states, attachment queue announcements,
   file validation, save/upload retries, navigation failures and the
   reload link. Keep English status literals used as internal queue values
   separate from the display labels. In `attachment-browser.js`,
   `notebooks.js` and `storage-connections.js`, cover confirmation/delete
   feedback, default change, read-only hints and connection-path help.
   Use the same catalog for restored layouts and dialog swaps. Keep
   `/preview` Markdown output and its sanitization unchanged, along with
   `/save`'s success fields `key`, `etag`, `front_matter`, attachment
   validators, the in-memory file queue and acknowledged-upload retry behavior.

## Acceptance

- Check translated full pages and HTMX navigation for first use, notebook
  switching, default selection, library filters, dialogs and direct links,
  with English fallback on unsupported locales. Check document title,
  breadcrumbs, visible counts, navigation history and keyboard focus in
  both themes and at mobile and desktop widths.
- Exercise native and browser saves, including successful creation, malformed
  metadata, conflicts, read-only policy and storage failure. Check JSON
  messages, localized browser statuses, queue announcements and retry with
  the same draft, validators and files. Cancel navigation with a dirty editor
  and verify the current state is retained.
- Exercise attachment search and category filtering, stale and successful
  orphan confirmation/delete, and attachment/preview downloads. Check
  localized feedback alongside unchanged owner checks, ETag semantics,
  Markdown content and browser API payloads.
- Run `go build ./...`, `go vet ./...`, `go test ./...` and
  `go test -race ./...` in Notes. Extend the existing frontend, navigation,
  attachment and default notebook checks. Use `NOTES_BROWSER_TEST=1` and
  `CHROMIUM_EXECUTABLE_PATH` for browser coverage, with a disposable loopback
  `TEST_DATABASE_URL` for integration flows.

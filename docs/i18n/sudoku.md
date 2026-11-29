# Sudoku localization plan

## Locale and rendering

1. Use the same catalog shape and locale selection as Chess. Embed an immutable
   per-language catalog in [the web package](../../sudoku/internal/web/web.go)
   and resolve the locale once in [the HTTP server](../../sudoku/internal/app/app.go).
   Serve private health probes and static assets through their existing paths.
2. Pass the locale through [the page and board view](../../sudoku/internal/app/pages.go).
   Set document `lang` and response `Content-Language`. The same `page`
   template serves normal requests and the HTML from which HTMX selects
   `#workspace`. Keep that contract and the existing no-store policy.
3. Negotiate from `Accept-Language` for pages, HTMX requests and browser
   errors. Keep the board's draft guard, signed Gateway identity,
   request-origin validation, and all routes and query parameters.

## Text and formatting

- Cover the account header, navigation, setup/example board, Sessions and
  Archive cards, collection tiles, play controls, save statuses, keyboard and
  screen-reader labels, and empty/error states in
  [the templates](../../sudoku/internal/web/templates.html).
- Translate display labels for the five difficulty values. Use whole patterns
  for difficulty-based game titles, numbered puzzles, the preview-board ARIA
  labels, and completion counts. Keep difficulty keys, collection keys, tile
  numbers, original boards, and pencil-mark encoding. Format saved dates by
  locale while retaining the machine-readable `datetime` and UTC basis.
- [The browser editor](../../sudoku/internal/web/static/sudoku.js) rebuilds cell
  labels after edits, generates save/retry/conflict/session statuses, updates
  the Archive link after completion, confirms draft navigation, and generates
  navigation recovery text. Render the corresponding messages from the same
  server catalog in escaped data. For cell labels, use the same reorderable
  variants in Go and JavaScript for coordinates, a clue, an entered digit,
  pencil marks, and an empty cell. Keep localized text available to newly
  mounted editors after swaps. Render the example-board label with each
  difficulty option for immediate preview updates.
- Apply the [HTTP result classifier](../../sudoku/internal/app/app.go) to
  localized browser text and plain-text errors at the response boundary.
  The save client already handles 401, 409, and other failures by status and
  supplies its own copy. Preserve the save JSON fields, state, status, and
  revision semantics. Localize native form messages in
  [game handlers](../../sudoku/internal/app/games.go) and unavailable puzzle
  responses in [puzzle handlers](../../sudoku/internal/app/puzzles.go).

## Verification

- Check English fallback and a second locale on setup, Sessions, Archive,
  puzzle collections and play. Test localized labels before and after changing
  difficulty or editing a cell. Confirm preview, completion, archive/resume,
  conflict recovery, keyboard input, and dirty-board navigation under HTMX.
- Run `go build ./...`, `go vet ./...`, `go test ./...`, and
  `go test -race ./...` in Sudoku. Use a disposable loopback
  `TEST_DATABASE_URL` and `CHROMIUM_EXECUTABLE_PATH` for the existing
  persistence and production-CSP checks. Verify both themes and layouts with
  expanded translated copy.

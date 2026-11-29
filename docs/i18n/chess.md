# Chess localization plan

Chess serves signed-in matches and puzzles on the app host, and guest bootstrap,
guest play, and anonymous viewing on the share host. The English and Hungarian
catalogs should cover each of these browser surfaces. The Stockfish worker,
engine protocol, puzzle preparation CLI, and operational logs use their existing
technical messages.

## Locale and rendering

1. Embed the [Hungarian JSON catalog](../../chess/internal/web/locale/hu.json)
   and use the English source messages directly for English. Use the already
   resolved `golang.org/x/text` version for matching `Accept-Language` against
   `en` and `hu`. Choose the language once for application requests and make
   it available to every call to `Server.render`, including direct calls in
   tests. Keep the locale's zero value usable as English in test pages.
2. Set the document language in the `top` template. Set `Content-Language` on
   localized HTML and human-facing text errors. Preserve `no-store` and the
   existing `Vary: HX-Request` behavior and add `Accept-Language` to
   `Vary`. Keep health probes, JSON exchange, static assets, and successful
   exports on their existing response contracts.
3. Apply the browser header on both hosts, including guest bootstrap and
   POST feedback. Use English when the header is absent or has no supported
   language.
4. Keep the 19 existing template definitions and their swap targets. Use the
   root locale where template dot changes inside a range, and pass locale
   explicitly to `collection`, `branch-state`, and `turn-indicator` or use
   equivalent localized view data. The `state` and `puzzle-state` fragments
   need the same locale as their enclosing documents. Treat `chess960-position`
   as data-only, with refresh feedback in the surrounding page.

## Text inventory

| Source | Browser text and treatment |
| --- | --- |
| [Templates](../../chess/internal/web/templates.html) | Shared header, navigation, skip link, title, alerts, Sessions and Archive filters/cards, normal/custom/Fischer random setup, board tools, validation and move controls, match management, export menu, guest instructions, promotion and clipboard dialogs, and collection/branch navigation. Include labels, legends, titles, placeholders, ARIA labels, confirmation data, and noscript copy. Keep markup in templates and translate complete phrases around variables. |
| [Match handlers](../../chess/internal/app/app.go) | Page titles, notices, authorization and form errors, request conflicts, deletion and invitation states. Format the complete match title with host and opponent placeholders. Translate the missing-host label and produce Stockfish difficulty labels by `BotLevel`, including existing persisted bot matches. Human names remain user data even when they resemble bot names. |
| [Game and store](../../chess/internal/game/game.go) | Give visible match statuses and end reasons display labels. Persist `pending`, `active`, and `completed` as before. Known reasons include checkmate, stalemate, 75-move rule, insufficient material, fivefold repetition, resignation, and imported result. Keep PGN result markers, move notation, FEN, ECO data, and UCI payloads. Derive the turn image from a color value or preserve the existing English `State.Turn` value used by the template and state data. Localize the turn text independently. |
| [Puzzle handlers](../../chess/internal/app/puzzles.go) and [embedded collection](../../chess/internal/db/seeds/puzzles.json) | Collection title and description, numbered puzzle titles, starting-position labels, side to move, branch counts, remaining moves, completion and error messages. Match the generated `Mate challenge {number}` title pattern and translate it through one entry. Leave custom metadata as a display fallback. Keep collection keys, slots, proof digests, JSON state, and stored definitions stable. |
| [Match and setup script](../../chess/internal/web/static/chess.js) | Draft protection, Chess960 refresh, castling button labels, export/copy feedback, refresh, move, and connection notices. Keep submitted UCI values separate from action labels. |
| [Puzzle script](../../chess/internal/web/static/puzzles.js), [guest script](../../chess/internal/web/static/guest.js), and [navigation script](../../chess/internal/web/static/navigation.js) | Puzzle castling, session expiry and retry, guest token validation and network failure, navigation retry. Read localized strings from escaped, server-rendered data. The early guest script removes the fragment before the body parses, then reads user messages on DOM readiness. Reuse localized server error summaries when fetched HTML supplies them. |
| [GIF response](../../chess/internal/app/gif.go) | Translate the known budget/busy errors and preserve HTTP 422/503, retry timing, attachment behavior, and the GIF copyright comment. |

## Errors and message formatting

- Match existing sentinel errors by identity. For FEN, PGN, move, and puzzle
  validation that currently exposes an error string, keep useful details
  through a typed error carrying the English message pattern and arguments.
  Preserve wrapped store classifications and use the underlying validation
  message only when recognized. Report unexpected errors through existing
  logging and use the safe localized fallback at the response boundary.
- Use complete, reorderable messages for match titles, turn/color phrases,
  puzzle counts, and count-dependent copy. Support singular and plural for
  English and the appropriate Hungarian form when a number precedes a noun.
  Keep SAN and other chess notation as argument values when used in a label.
  Preserve Go format arguments such as `%d` and browser placeholders such as
  `{move}` in translations.
- Keep JavaScript translation data available across HTMX replacement, or
  supply it in the fragment that owns a script's state. Use the document
  catalog for browser-generated strings and assign them as text.

## Verification

- Check catalogs and placeholders with representative English and Hungarian
  templates. Exercise a signed-in list, setup forms and a retained invalid
  PGN draft, pending and completed match states, and a puzzle page plus its
  move fragment. Verify a Hungarian bot label without changing `BotLevel`.
- Check signed-in, guest, and viewing responses with Hungarian and with an
  unsupported preference. Verify correct turn artwork, unchanged state JSON
  and URLs, language headers, and the guest fragment exchange. Keep GIF
  errors and successful download headers under test.
- Use production-CSP browser checks for navigation, drafts, game moves,
  promotion, puzzles, and guest bootstrap in both languages. Cover mobile
  and desktop layouts in both themes. Run the Chess build, vet, test, race,
  and puzzle verification commands from the module. Set disposable
  `TEST_DATABASE_URL` and `CHROMIUM_EXECUTABLE_PATH` for integration and
  browser checks.

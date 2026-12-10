# Localization

All first-party UIs use the browser's `Accept-Language`, English source messages
and Hungarian translations. Preserve the existing fallback, regional matching,
quality weights, `Content-Language`, `Vary: Accept-Language` and private cache rules.
Use full sentences with placeholders so languages can reorder names and counts.
User names, board/card content, custom types, URLs and API values are not translated.

Catalogs belong to each independent service. Landing and Dev Tools use
`internal/locale/<tag>.json`; other apps use `internal/web/locale/<tag>.json`.
Files uses one catalog for server and browser copy. Dev Tools keeps independent
browser catalogs at `internal/web/static/<tag>.json`, loaded by the selected
language tag with source-text fallback. Notes, Chess and Sudoku derive their keyed
browser messages from the selected catalog. Each service owns its implementation
and catalogs; there is no shared repository dependency.

To add a language, copy `hu.json` to a BCP 47 filename such as `de.json`, retain
every English source key and translate every value, including placeholders.
The embedded catalog registry automatically includes it in language negotiation,
HTML language tags and browser messages. Landing also pre-renders its public page
for every discovered language. No new enum branch or separately fetched browser
catalog is needed for services that embed browser messages in HTML. Dev Tools
requires a matching browser catalog for each backend language and an empty
`static/en.json` for source-text fallback; its two catalog sets are validated
independently. Each service can be built and released independently; add the
language's catalogs to each service being released. Extend language-specific date
layouts or third-party language packs where applicable (for example cRonstrue).

Landing's configurable card names/descriptions are translated inside each app
record: `"translations":{"hu":{"name":"…","description":"…"}}`. The base
`name` and `description` are the English fallback. New cards and new language keys
work through config alone, for local subdomains and external URLs alike. Config
languages automatically join browser negotiation and public-page pre-rendering;
fixed interface text falls back to English until that language has a UI catalog.
Missing fields fall back to the card's English text. All text is HTML-escaped.
Never add configured content to an interface catalog or translate it by matching
its text against a catalog key. Reference config checks require complete card
translations for every language supplied by that config or the fixed interface.

Planner translates built-in template previews. Newly created built-in boards
retain a `builtin_type` marker, so their copied template/column labels can follow
the browser language without changing stored names, revisions or API identifiers.
Historical boards have no reliable template provenance and keep their saved
labels, as custom boards do. User-authored content is never translated by matching
its text against a catalog. Color identifiers remain canonical in API requests.

Every UI change must include translations for visible and accessible text,
placeholders, empty/loading states, generated labels, dialogs and failure paths.
Module `go test` checks catalog discovery, fallback and literal translation coverage.
`make test-localization` adds catalog key/placeholder/duplicate checks, deployed
Landing card coverage and raw-copy checks for all app templates. The parent
CI runs those cross-repository checks; component CI runs its Go tests. Checks cannot
infer every dynamically composed message: keep dynamic source lists covered by
focused tests and inspect rendered screens in both languages and themes at mobile,
tablet and desktop widths. These checks do not generate or machine-translate copy.

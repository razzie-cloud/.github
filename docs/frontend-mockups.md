# Frontend design mockups

## Collections views proposal

Open [Order overview](../services/collections/docs/mockups/index.html) in light mode or
[dark mode](../services/collections/docs/mockups/dark/index.html). Try switching the
Customers join, rearranging columns and opening a dependent view from the
blocked deletion dialog. The [screen guide](../services/collections/docs/mockups/README.md)
links to the screenshots and explains the sample data. This preview lives in
the independent local Collections checkout and resets on reload.

## Dev Tools proposal

The [light tool directory](../services/devtools/docs/mockups/index.html) and
[dark directory](../services/devtools/docs/mockups/dark/index.html) cover the nine
first-release tools: JSON, tokens, time, encoding, URLs, UUIDs, text diff,
hashes/random data and DNS. Search, category filters, independent favorites,
whole-card navigation, Clear and fixed example actions are interactive.
Inputs are discarded on leaving a tool; DNS makes no external request.

The [screen guide](../services/devtools/docs/mockups/README.md) lists all screens and
fixture limitations. These remain static design previews. Dev Tools now implements the reviewed
screens as a protected app; see its [guide](../services/devtools/README.md) and
[verification](../services/devtools/docs/verification.md). Chromium checked all ten screens in both
themes at 320/390/768/1440 pixels, including alignment, navigation, fixtures and
input clearing. Sixteen screenshots were saved; representative views were
visually inspected. See the screen guide for coverage and limits.

## Notes Diagrams proposal

The [light library](../services/notes/docs/mockups/diagrams.html) and
[dark library](../services/notes/docs/mockups/dark/diagrams.html) add **Diagrams** below
Notebooks in the Notes sidebar. Landscape preview cards span two note-width
tracks, with notebook/type filters, search, pins and whole-card opening.
The [light editor](../services/notes/docs/mockups/diagram-editor.html) and
[dark editor](../services/notes/docs/mockups/dark/diagram-editor.html) demonstrate assisted
Mermaid source editing, a fixed example preview, zoom and source/SVG exports.
Diagrams use explicit Save like Notes, without attachments or checkpoint history.

See the [screen guide](../services/notes/docs/mockups/README.md#diagrams-proposal),
[library screenshot](../services/notes/docs/mockups/diagrams-desktop.png) and
[dark editor screenshot](../services/notes/docs/mockups/dark/diagram-editor-desktop.png).
Brave/Chromium passed both screens/themes at 320/390/768/1440 pixels, including
filters/cards/focus, all sample types, new starters, assisted insertion,
save success/failure/conflict draft retention, read-only controls, zoom,
export dialog and theme navigation. Eight screenshots were saved and
representative views inspected. Requests were local GETs with no submitted
values, failed responses or browser/CSP errors. Saves are simulated; previews
are authored SVGs rather than a live Mermaid renderer. Those checks exercised
mockup pages only.

Notes now implements this design with live local Mermaid rendering, source
assistance, ordinary conditional notebook saves, persistent pins and source/SVG
exports. The static examples above remain mockups. See the
[production reference](../services/notes/docs/architecture.md#diagrams) and
[verification record](../services/notes/docs/verification.md#diagrams-2026-12-08). The
follow-up adds separate **Diagram books** with notebook setup and a shared default,
a dedicated S3 directory and aligned editor panes; see the
[book verification](../services/notes/docs/verification.md#diagram-books-and-shared-defaults-2026-12-08).
The earlier static mockups retain their original combined-library proposal.

## Notes notebook cards proposal

The notebook redesign in [light](../services/notes/docs/mockups/notebook-cards.html) and
[dark](../services/notes/docs/mockups/dark/notebook-cards.html) replaces note rows with
portrait paper cards, fades overflowing previews and removes the redundant
**Find a thread** and **Make room for an idea** boxes. Pin buttons keep pinned
notes first, with recent-update order within each group. Search, whole-card
opening, independent tags and gold hover/focus outlines work in the fixtures.

See the [screen guide](../services/notes/docs/mockups/README.md#notebook-paper-cards-proposal),
[desktop](../services/notes/docs/mockups/notebook-cards-desktop.png) and
[dark mobile](../services/notes/docs/mockups/dark/notebook-cards-mobile.png).
Brave/Chromium passed both themes at 320/390/768/1440 pixels, covering paper
ratios, fades, pin ordering/focus, search, theme links and card/tag targets.
Four screenshots were saved; representative views were visually inspected.
Requests were local GETs with no browser/CSP errors or failed responses.
These are static samples; pins reset on reload. The production UI now implements the reviewed cards with durable personal pins,
including read-only notebooks; see the
[verification record](../services/notes/docs/verification.md#notebook-cards-and-pins-2026-12-06).
The static proposal's pins still reset on reload. Its original checks did not
include live SSO/S3 acceptance.

## Planner task list

Try the [light](../services/planner/docs/mockups/task-list.html) or
[dark](../services/planner/docs/mockups/dark/task-list.html) preview. Each sample board
remembers its own Columns or List selection and its color and column filters in this tab.
See the [screen guide and screenshots](../services/planner/docs/mockups/README.md#small-screen-task-list).
The [Planner reference](../services/planner/docs/reference.md#board-views) describes the implemented controls and per-tab preferences.

## Planner board proposal

Planner’s [light board](../services/planner/docs/mockups/index.html) and
[dark board](../services/planner/docs/mockups/dark/index.html) now use direct card and
column manipulation. Drag a card to its new position or a column’s grip to move
it with its cards. Clicking a grip reveals **Place here** destinations for
keyboard/tap use; movement opens no dialog. Card creation is inline, with optional
Markdown under **Add description**. One detailed editor remains for existing cards.

Each card shows a single color circle. Clicking it opens six swatches in an
anchored native popover, with a checkmark for the current choice, accessible color
names, arrow-key navigation and Escape/outside dismissal. Choosing a swatch applies
it without a second Save step. Generated IDs, repeated Move links, color dropdowns,
colored card borders and duplicate Add card controls have been removed.

[Your boards](../services/planner/docs/mockups/boards.html) previews actual column names
and card counts, alongside each board’s total cards/columns. Board creation uses
an inline contextual panel. [Board types](../services/planner/docs/mockups/board-types.html)
keep Simple, Kanban and Weekly plan defaults, plus custom names, optional Markdown
and a variable ordered column list. Grips replace the editor’s up/down buttons.
Column reordering preserves each card’s column and an open composer’s draft.

See the [UX rationale and screen guide](../services/planner/docs/mockups/README.md#ux-cleanup),
[desktop board](../services/planner/docs/mockups/index-desktop.png),
[named board previews](../services/planner/docs/mockups/boards-desktop.png),
[dark mobile color popup](../services/planner/docs/mockups/dark/color-picker-mobile.png) and
[custom type editor](../services/planner/docs/mockups/type-editor-desktop.png).

Brave/Chromium passed all three full pages and the empty-board state in both
themes at 320/390/768/1440 pixels (32 layouts). Checks cover contained scrolling,
inline creation, swatch positioning/selection and Escape/focus, six-column custom
types, safe Markdown, detailed card editing, native card/column mouse dragging,
click/keyboard placement, column/card association, draft retention, themes,
first use and failed-receipt retry. All 420 requests were local GETs without
submitted draft values; no unexpected browser/CSP errors or failed responses
occurred. Forty screenshots were saved; representative desktop/mobile views were
visually reviewed. HTML local references, unique IDs, exact shared assets and
whitespace checks passed. Temporary fixture servers and browsers were closed.
Other browser engines and physical touch devices were not exercised.

`services/planner/` is registered as a Git submodule using
`git@github.com:razzie-cloud/planner.git`. Its initial commit remains local and must
be published before the parent pin; see the [repository handoff](../services/planner/README.md#repository-status).
Production now implements this design with signed Gateway identity, PostgreSQL
state, revision-checked ordering and the embedded UI. The production follow-up
uses gold hover/focus outlines and whole-card opening, safe Markdown descriptions,
colored top borders with attached down-chevron color tabs, twelve colors in a
4×3 picker, and per-column counts inside colored circles. New boards use a
centered dialog, and board deletion requires confirmation and a current revision.
The static concept pages above retain the earlier circle/inline-panel proposal;
current production previews live in Planner's `docs/screenshots/`. See the
[service reference](../services/planner/docs/reference.md) and
[production verification](../services/planner/docs/verification.md). The design fixtures
remain independent browser-tab samples. Production passed build/vet/full/race
checks, real PostgreSQL/browser flows, both image builds and platform validation;
see the verification record for coverage. Publication and deployment remain pending.

## Chess custom game proposal

The [light preview](../services/chess/docs/mockups/custom-game.html) and
[dark preview](../services/chess/docs/mockups/dark/custom-game.html) give the custom-game
board its own desktop column, with position input and match details alongside.
Board editor / FEN / PGN source choices show one input panel at a time; less-used
position rules start collapsed. Tablet and mobile layouts stack the workspace.
See the [screen guide](../services/chess/docs/mockups/README.md) and
[desktop screenshot](../services/chess/docs/mockups/custom-game-desktop.png).
All interactions use local sample state or authored GET receipts; no match is
created and no form values are sent. Production templates are unchanged.

Brave/Chromium passed both themes at 320/390/768/1440 pixels, including keyboard,
source/draft behavior, position tools, theme links and simulated creation. Four
screenshots were saved; no browser/CSP errors or failed responses occurred.
Local references and whitespace checks passed. Service tests and live validation
were not part of this static proposal.

Chess now implements the reviewed custom-game layout and extends it to normal
and Fischer random creation. Simple creators show board previews without the
custom editor. Chess960 now opens a random layout and provides a top-right HTMX
Refresh button using Gateway's icon; creation uses the displayed layout. Custom
validation and creation use the chosen source and retain inactive drafts on input
errors.
See [creator verification](../services/chess/docs/verification.md#match-creators--26-november-2026)
and the [normal-game screenshot](../services/chess/docs/screenshots/setup-standard-light-1440.png).

Chess's three production setup forms now also offer Stockfish or Patricia with
five relative difficulty levels. The production Opponent dropdown lists each engine
directly, with a labeled range slider for difficulty. Switching opponents retains
drafts, and custom validation retains the selected engine and bot level. See the
[desktop bot setup](../services/chess/docs/screenshots/setup-bot-light-1440.png),
[dark mobile setup](../services/chess/docs/screenshots/setup-bot-dark-390.png) and
[chess bot worker reference](../services/chess/docs/bots.md).

## Notes attachment browser proposal

The attachment browser in [light](../services/notes/docs/mockups/attachment-browser.html)
and [dark](../services/notes/docs/mockups/dark/attachment-browser.html) adds **Attachments**
to the selected notebook's sidebar, including on mobile. **All attachments** and
**Orphaned** categories show searchable files, parent notes/paths, sample sizes
and downloads. Orphaned files in writable notebooks have a confirmation before
simulated deletion. Read-only and empty notebooks are included.

Notes currently retains attachments in S3 when their parent note is deleted or
externally moved/renamed; there is no automatic cleanup. They remain accessible
by the owner through the API. Orphaned means the parent note path is missing,
not merely that its Markdown no longer links to a file. The proposal explains
this retention alongside the list.

See the [screen guide](../services/notes/docs/mockups/README.md#attachment-browser-proposal),
[desktop screenshot](../services/notes/docs/mockups/attachment-browser-personal-desktop.png)
and [dark orphaned mobile screenshot](../services/notes/docs/mockups/dark/attachment-browser-orphaned-mobile.png).
Deletion outcome examples cover changed files, restored parent notes and
unavailable storage. These previews make local GET requests only; their searches
and simulated deletions do not change Notes or storage.

Brave/Chromium passed 32 light/dark notebook layouts at 320/390/768/1440 pixels,
including search, sample downloads, theme context, categories, keyboard/focus,
confirmation/cancellation, retained files on failures and receipt retry. Twenty
screenshots were saved and representative views visually reviewed. References,
IDs, account-header equality and whitespace checks passed; temporary previews
were stopped. No production service checks, live SSO/S3, publication or deployment ran.

Notes now implements the attachment sidebar, paged browser and confirmed orphan
deletion in its embedded UI. Parent checks distinguish missing notes from
unindexed/unreadable notes; deletion rechecks the parent, current file validator
and read-only policy. HTMX keeps the shell, filters and existing history entry.
Production shows indexed global file totals and a verified per-page orphan count,
with a submitted search form; the static previews retain their sample fixtures.
See [implementation verification](../services/notes/docs/verification.md#attachment-browser-2026-11-23).

Implementation passed Notes build, vet, full tests and race tests with disposable
loopback PostgreSQL and in-memory S3 (192 tests per suite). All five maintained
browser regressions passed. The new overview covered both themes at
320/390/768/1440 pixels, including downloads, conditional deletion, failures,
history, read-only/empty notebooks and draft protection. Production screenshots
were visually reviewed; shared account-header and whitespace checks passed.
Temporary fixtures were removed. No live SSO/provider acceptance, publication or
deployment ran.

## Notes save-time attachments proposal

The existing-note editor in [light](../services/notes/docs/mockups/attachments.html) and
[dark](../services/notes/docs/mockups/dark/attachments.html) queues multiple files across
repeated selections, with a visible list and individual removal. **Save changes**
uploads the queue with a progress bar; there is no separate upload button.
Already attached files share the pending files' icons and retain their individual
**Remove** action, including newly saved attachments, while preserving the draft
and pending queue.
The new-note editor in [light](../services/notes/docs/mockups/attachments-new.html) and
[dark](../services/notes/docs/mockups/dark/attachments-new.html) supports the same flow
before the first save. Both use the current notebook sidebar and account header.

Use **Add sample files** or select local files, then Save. **Preview save outcomes**
demonstrates interrupted uploads with retained drafts and retry, and note conflicts
that leave files pending. All operations are simulated; file contents and editor
values are never sent. See the
[screen guide](../services/notes/docs/mockups/README.md#save-time-attachments-proposal),
[pending-files screenshot](../services/notes/docs/mockups/attachments-desktop.png) and
[dark mobile progress](../services/notes/docs/mockups/dark/attachments-progress-mobile.png).
Notes now implements this flow in its embedded production editor. These previews
remain independent sample fixtures.

Brave/Chromium passed both editor flows in light/dark at 320/390/768/1440 pixels,
including repeated native file selection, keyboard/focus, individual removal,
upload progress, retained drafts, interrupted-upload retry, conflicts, and
existing/newly saved attachment removal with failure/retry, plus matching file
icons and filename alignment before/after saving.
Twenty-two screenshots were refreshed; attached-file icons and Remove controls were visually
reviewed on desktop/mobile in both themes. All requests
were local GETs without submitted values or file contents. Local-reference,
account-header equality and whitespace checks passed; temporary preview
processes were stopped. No production service checks, live SSO/S3, publication
or deployment ran.

Implementation passed Notes build, vet, full tests and race tests with disposable
loopback PostgreSQL and in-memory S3 (169 tests in each suite). All four maintained
browser regressions passed, including real attachment uploads/downloads,
keyboard selection, size/name checks, partial retry, conditional saves/removal,
retained drafts/history, expired sessions and read-only controls. Both themes
covered 320/390/768/1440 pixels. Production screenshots were visually reviewed;
shared account-header and whitespace checks passed. Temporary fixtures were
removed. See the [implementation verification](../services/notes/docs/verification.md#save-time-attachment-queue-2026-11-23).
No live SSO, production S3, publication or deployment ran.

## Notes default notebook proposal

The library preview in [light](../services/notes/docs/mockups/default-notebook.html) and
[dark](../services/notes/docs/mockups/dark/default-notebook.html) adds **Make default** beside
the current notebook title, following the current sidebar navigation. The
[notebook management preview](../services/notes/docs/mockups/default-notebooks.html) adds the
same action to each notebook card. A **Default notebook** badge and sidebar star
identify the choice. Switching notebooks leaves the default alone; opening Notes
without an explicit notebook opens the chosen default.

Try the action, then **Open Notes** in the preview bar. The demo preference lasts
in the current browser tab only; authored HTMX receipts make no backend writes.
Read-only and empty notebooks are included. See the
[screen guide](../services/notes/docs/mockups/README.md#default-notebook-proposal),
[library screenshot](../services/notes/docs/mockups/default-notebook-action-desktop.png) and
[dark management screenshot](../services/notes/docs/mockups/dark/default-notebooks-desktop.png).

Brave/Chromium checked 40 light/dark layouts at 320/390/768/1440 pixels, default
selection from both screens, launch behavior, explicit links, themes, focus,
alignment, and failure/retry. Twelve screenshots were visually reviewed; local
references and whitespace checks passed. This is a static proposal; production
persistence and service checks were not part of this work.

Notes now implements the reviewed default-notebook controls with durable,
owner-scoped PostgreSQL preferences. Its header service link opens the saved
default, explicit notebook links keep their destination, and removal falls back
to the first remaining notebook alphabetically. Add/edit/remove and crypt
recovery controls remain available. HTMX changes refresh the full notebook
context while retaining library filters and the current URL/history entry.
First-notebook creation saves the default atomically, preserving it when more
notebooks are added or renamed. Existing accounts' current fallback is saved
on migration without overwriting explicit choices.

Implementation passed Notes build, vet, full tests and race tests using
disposable loopback PostgreSQL and in-memory S3. The maintained browser tests
covered default selection and persistence through real handlers, launch behavior,
keyboard, themes, URL/history retention, failure/retry and existing navigation
and sidebar flows. Production screenshots were visually reviewed. Initial
concurrent checks hit storage/navigation timeouts; isolated reruns passed.
Whitespace and shared account-header equality checks passed; the temporary
database was removed. No live SSO, production S3, publication or deployment ran.

## Notes notebook sidebar proposal

The [light preview](../services/notes/docs/mockups/notebook-sidebar.html) and
[dark preview](../services/notes/docs/mockups/dark/notebook-sidebar.html) list every sample
notebook directly in the sidebar, replacing the library's notebook dropdown.
Selection updates the notebook's library, tags and access state together.
Management remains separate, and mobile shows the full list in two columns.
Fixtures include writable, read-only and empty notebooks; no backend writes occur.
See the [screen guide](../services/notes/docs/mockups/README.md#notebook-sidebar-proposal),
[desktop screenshot](../services/notes/docs/mockups/notebook-sidebar-desktop.png) and
[dark mobile screenshot](../services/notes/docs/mockups/dark/notebook-sidebar-mobile.png).

Notes now implements the notebook links, selection and wrapping inline hashtags
in its embedded UI. Manage notebooks and Connections remain separate sidebar
links, and notebook selection preserves the existing HTMX history and draft
guards. Lock indicators account for connection-level read-only policy as well
as notebook policy. The static previews remain sample fixtures.

Implementation checks passed `go build ./...`, `go vet ./...`, `go test ./...`
and `go test -race ./...` in Notes, with disposable loopback PostgreSQL and
in-memory S3 fixtures (164 tests passed). Both maintained browser regressions
passed: four notebook states in light/dark at 320/390/768/1440 pixels, inline
tag selection, long names, alignment, settings navigation, fresh history,
unsaved-draft guards, preview lifecycle and authentication-error recovery.
Production-template screenshots were visually reviewed. Whitespace and shared
account-header equality checks passed. The temporary database was removed.
Browser fixtures do not establish live SSO or production S3 acceptance. Nothing
was published or deployed.

## Files shares overview

The [Shares preview](../services/files/docs/mockups/shares.html) and
[dark preview](../services/files/docs/mockups/dark/shares.html) collect links from all
directories. Every authenticated Files preview includes the sidebar entry.
Cards show the source directory, path, access and Active/Expired status.
[Empty](../services/files/docs/mockups/shares-empty.html) and
[creation](../services/files/docs/mockups/share-create.html) screens cover discovery and
new links. Revocation is simulated in previews; production implements the
owner-scoped `/shares` route and returns there after real revocation.
See the [screen guide](../services/files/docs/mockups/README.md#shares-overview).

Verification passed Files build, vet, tests and race tests. Maintained browser
fixtures checked the production overview, creation/empty states, real revocation,
HTMX navigation, direct links and fresh Back/Forward restoration in both themes
at 320/390/768/1440 pixels. Mockup checks covered 112 layouts and 1008 local GETs,
with no unexpected browser/CSP errors or failed responses; primary sidebar and
sharing screenshots were refreshed and representative screenshots visually
reviewed. Local-reference and whitespace checks passed. PostgreSQL integration
skipped with `TEST_DATABASE_URL` unset; in-memory S3 tests ran. No live
S3/authentication, publication or deployment was performed.

## Shared Files recipient layout proposal

The [single-file preview](../services/files/docs/mockups/public-file.html) and
[dark preview](../services/files/docs/mockups/dark/public-file.html) replace the one-row
table with a compact file card, one filename, format/size and labeled Preview
and Download actions. **Read-only** appears once beside **Shared with you**;
the header, caption and footer no longer repeat it. The matching
[folder preview](../services/files/docs/mockups/public.html) keeps its file table and
adds useful item counts. Public pages omit account and management controls.

Filename and folder links use neutral table text in both themes. The color
follow-up checked eight layouts at 320/390/768/1440 pixels, including focused
links and HTMX-loaded names, and refreshed the four folder screenshots.

Review the [dark proposal screenshot](../services/files/docs/mockups/dark/public-file-proposal.png)
and [mobile screenshot](../services/files/docs/mockups/dark/public-file-mobile.png).
The [screen guide](../services/files/docs/mockups/README.md#shared-recipient-layout-proposal)
links both themes and describes the sample folder, empty-folder, preview and
simulated download interactions. Production now implements the reviewed layout;
the static previews remain independent fixtures.

Headless Brave/Chromium checked all four full pages in light/dark at
320/390/768/1440 pixels: headings, one access label, images, overflow,
folder/breadcrumb/theme/deep-link navigation, empty state, preview closing,
Escape, keyboard/focus return, download receipts and control/icon alignment.
Twelve screenshots were visually reviewed. Local-reference and whitespace
checks passed, with no unexpected browser/CSP/console errors or failed
responses; page traffic consisted of local GETs. Temporary preview processes
were stopped. No Go service checks, live S3/authentication, publication or
deployment ran for this static mockup.

The Files implementation uses one access indicator, a single-file card with
format/size and labeled actions, and a compact recipient table with neutral
filename links. Folder counts describe the current listing page when paginated.
Existing capability URLs, password gates, safe previews, Cast controls,
HTMX navigation and download behavior are preserved. The styles load only on
public pages; account headers and management layouts retain their existing rules.

Implementation checks passed `go build ./...`, `go vet ./...`, `go test ./...`
and `go test -race ./...` in Files. PostgreSQL integration skipped because
`TEST_DATABASE_URL` was unset; in-memory S3 fixture tests ran. Headless
Brave/Chromium exercised real handlers with in-memory share/storage fixtures
across 64 light/dark layouts at 320/390/768/1440 pixels: single files, folders,
empty folders, pagination, unsupported formats, MP4 controls, long filenames and
password screens. Checks covered neutral links after HTMX swaps, single access
labels, assets, overflow, alignment, previews/close/Escape/focus and media cleanup.
Sixteen production screenshots were visually reviewed; there were no unexpected
CSP/console/page errors or failed responses. The maintained panel-navigation
browser regression also passed, covering management/public navigation, history,
dialogs and safe errors. Temporary browser fixtures were removed. No live S3,
PostgreSQL, Cast receiver, publication or deployment acceptance ran.


## Gateway user access proposal

The [light Users preview](../services/access-gateway/docs/mockups/activity.html#users) and
[dark preview](../services/access-gateway/docs/mockups/dark/activity.html#users) add a short
Users description and separate **Name**, **UUID**, **Role**, and **Enabled**
columns. Switching a user off opens a confirmation warning about deleting all
gateway/app sessions and blocking further login attempts until re-enabled.
Cancel/Escape keeps access enabled; the signed-in administrator is protected.
Re-enabling permits a new sign-in without restoring deleted sessions.

Review the [desktop panel](../services/access-gateway/docs/mockups/users-desktop.png),
[dark mobile panel](../services/access-gateway/docs/mockups/dark/users-mobile.png), or
[mobile warning](../services/access-gateway/docs/mockups/users-disable-mobile.png).
The [gateway screen guide](../services/access-gateway/docs/mockups/README.md#user-access-proposal)
records all twelve screenshots and the sample behavior. Authored HTMX receipts
simulate changes locally; production implementation is described below.

Brave/Chromium checked both themes at 320/390/768/1440 pixels, alignment,
overflow, keyboard/focus, Cancel/Escape, disabling/re-enabling, session deletion
and counts across filter/refresh swaps, theme links, and existing device editing.
Member pages still omit administration controls. Two intentionally blocked
requests passed state-retention/retry checks. All 324 HTTP requests were local
GETs without submitted values; no unexpected browser/CSP or HTTP errors occurred.
Twelve screenshots were visually reviewed; relative-reference and whitespace
checks passed. No Go checks, live authentication, publication or deployment ran.

The gateway now implements the reviewed panel in its embedded PicoCSS/HTMX UI.
A PostgreSQL migration defaults existing accounts to enabled. The admin action
locks actor/target rows in UUID order, coordinates with passkey/link completion,
and revokes all gateway sessions followed by their app sessions and SSO grants.
Disabled accounts are rejected by gateway, API, enrollment, SSO and forward-auth
checks. Redis cleanup failures retain disabled access; enabling requires a
successful sweep. Accounts, passkeys and unused links are retained. The UI
preserves scope filters, unrelated device drafts and surviving app selections.

Implementation verification passed `gofmt`, `go build ./...`, `go vet ./...`,
`go test ./...` and `go test -race ./...` in the gateway with disposable loopback
PostgreSQL/Redis. A targeted race check also covers in-flight one-time-link login.
Tests cover administrator/self protection, concurrent admin changes, in-flight
passkey login, real signed assertions, unavailable links,
revocation across replicas, pending SSO grants, namespace isolation, cleanup
failures and authoritative error rendering.

Chromium exercised real handlers/backends across 16 administrator/member layouts
in both themes at 320/390/768/1440 pixels, keyboard confirmation/Cancel/Escape,
focus, error recovery, retained drafts/selections/filters, real session removal,
and re-enabling. Ten deliberately injected 503 responses and one blocked network
request retained usable controls and accurate account state. Twelve production
screenshots were visually reviewed. A virtual CTAP2 authenticator completed
real enrollment and its separate login, old-cookie rejection after disabling,
and a fresh retained-passkey login after re-enabling; link login was rejected
while disabled, succeeded after enabling and rejected replay. No unexpected page
or CSP errors occurred. All 16 maintained passkey-flow browser scenarios passed.
The temporary harness was removed. No physical authenticator, publication or
deployment ran.

## Gateway compact device actions

The [member preview](../services/access-gateway/docs/mockups/activity-member.html) and
[dark member preview](../services/access-gateway/docs/mockups/dark/activity-member.html)
replace device **Manage** disclosures with pencil and trash icons. A pencil
replaces the name with a PicoCSS grouped text field, × cancel and ✓ save, without
increasing row height. Enter/Escape work, active devices stay protected, and an
inactive backup key demonstrates confirmed removal. The administrator activity
previews and all device-scope fragments use the same controls.

Review the [dark rename screenshot](../services/access-gateway/docs/mockups/dark/devices-edit-desktop.png)
or [mobile rename screenshot](../services/access-gateway/docs/mockups/devices-edit-mobile.png).
The [gateway screen guide](../services/access-gateway/docs/mockups/README.md#compact-device-actions-proposal)
records the interactions and remaining screenshots. These are browser-local
sample changes with authored HTMX receipts; draft names are never transmitted.
The static pages remain independent fixtures; production implementation is
recorded below.

Headless Brave/Chromium checked 16 admin/member layouts across both themes at
320/390/768/1440 pixels, including inline control/row alignment, keyboard flows,
long/escaped/invalid names, protected actions, confirmation/focus, removal counts,
empty states, filters/refresh, independent session selections and theme links.
One intentionally blocked rename request retained its draft and passed retry.
No unexpected page/CSP errors, HTTP failures, external requests or submitted
draft values occurred. Eighteen desktop/mobile screenshots were saved and
visually reviewed. Relative references and Git whitespace checks passed.
No Go checks, live authentication, publication or deployment ran.

The gateway now implements these controls in its embedded production templates,
PicoCSS and existing browser bridge. Real rename/removal forms retain their POST
routes, fields, independent administrator scopes, ownership checks and live-session
removal guards. Device errors target panel feedback so the inline draft survives;
successful activity-group mutations preserve other open device editors. Native
confirmation uses the same presentation and focus behavior as session removal.

Implementation verification passed `gofmt`, `go build ./...`, `go vet ./...`,
`go test ./...` and `go test -race ./... -skip '^TestDeviceUIBrowserHarness$'`
inside the gateway with newly created loopback PostgreSQL/Redis containers.
All 445 maintained tests passed; the temporary browser harness alone was excluded
from the race suite and removed afterward. Regression coverage includes protected
controls, escaped device names and error retargeting across validation,
authorization, conflict and dependency failures.

Chromium exercised real handlers across 16 administrator/member layouts in both
themes at 320/390/768/1440 pixels. Checks covered grouped-control alignment,
unchanged row height, Enter/Escape/cancel/focus, real renames reflected in session
names, invalid/long/escaped names, retained drafts and retries, independent scopes,
other activity mutations, confirmation and real removal/counts. Forged in-use
removal and member cross-owner rename were rejected. Forty-eight deliberately
injected or invalid mutation responses and one blocked network request retained
usable controls/drafts. No unexpected page/CSP errors occurred. Twenty-four
production screenshots were visually reviewed; mockup screenshots remain separate
examples. Parent/component whitespace checks passed. No physical passkey workflow,
production backend, publication or deployment was used.

## Gateway device and session user filters

The new [administrator preview](../services/access-gateway/docs/mockups/activity.html)
and [dark preview](../services/access-gateway/docs/mockups/dark/activity.html) add a
user icon and dropdown chevron to each activity list. Both default to the current
administrator, **razzie (you)**; one user or **All users** can be chosen separately
for Devices and Active sessions. Counts and empty states follow the selected
scope, and scoped refresh keeps it. The [regular-user preview](../services/access-gateway/docs/mockups/activity-member.html)
omits both filters and administration controls.

Review the [desktop dropdown](../services/access-gateway/docs/mockups/activity-dropdown-desktop.png)
or [dark mobile dropdown](../services/access-gateway/docs/mockups/dark/activity-dropdown-mobile.png).
The [gateway screen guide](../services/access-gateway/docs/mockups/README.md#device-and-session-user-filters-proposal)
describes the fixture behavior and screenshots. These are static PicoCSS/HTMX
mockups. The reviewed filters are now implemented in the gateway; the static
previews remain independent fixtures.

Verification covered 16 admin/member layouts across both themes at
320/390/768/1440 pixels and 80 primary scope switches, including counts, empty
states, independent filters, retained selections, scoped refresh, keyboard/focus,
theme navigation and existing sample mutations. All assets loaded and page
widths/headings passed. No browser/CSP errors, HTTP failures or transmitted draft
values occurred; all 526 page HTTP requests were local GETs. Twelve screenshots
were visually reviewed; relative-reference and Git whitespace checks passed.
No Go checks or live authentication ran for these static-only changes. Nothing
was published or deployed.

The control-alignment follow-up removes Refresh's inherited bottom margin and
uses matching 38px control heights, line heights and 16px icons. Heading counters
also use centered flex rows and explicit spacing. Parent AGENTS.md now records
the requirement to inspect text, counter, badge, icon and control alignment
visually as well as measuring bounds. Sixteen
admin/member layouts passed in both themes at the same four widths, including
centered heading counters, matching dropdown/Refresh top edges and icon centers,
filtering, scoped refresh
and keyboard Escape/focus. Twelve screenshots were refreshed and visually
reviewed. Browser/CSP, response and whitespace checks passed; no Go checks ran
for the static-only adjustment.

Gateway implementation now uses server-rendered user dropdowns with account
UUIDs or explicit `all` selections. Each list defaults to the current admin,
filters independently, and retains both scopes through refresh, device/session
mutations and user creation. Regular users receive only their own records even
with forged filter parameters. Device-in-use checks inspect all live sessions,
regardless of the displayed session scope. The reviewed control and counter
alignment is included, with long account names wrapping in menus and truncating
in closed controls. See [managing devices and sessions](../services/access-gateway/docs/reference.md#manage-devices-and-sessions).

Implementation verification passed `go build ./...`, `go vet ./...`, and all
443 tests in `go test ./...` with newly created loopback PostgreSQL and Redis.
`go test -race ./... -skip '^TestActivityBrowserHarness$'` passed every maintained
test; only the temporary fixture server was excluded while it ran separately,
then removed before the final full test run. Regression coverage includes
own/all/individual defaults, UUID/name ambiguity, invalid and empty scopes,
escaping, regular-user isolation, demotion, protection across independent scopes,
mutation retention and direct-load parameters.

Chromium checked real gateway handlers with those backends across 16 admin/member
layouts in light/dark at 320/390/768/1440 pixels. Keyboard disclosure, focus,
independent scope changes, refresh, retained drafts/app selections, empty and
maximum-length names, real rename/app/gateway deletion, user creation, direct
loads, regular-user forgery and failure recovery passed. Eight intentionally
injected 503 responses retained panels and scope; there were no unexpected
browser/CSP errors or failed responses. Twelve production screenshots were
visually reviewed, including controls, badges and headings. Parent/component
whitespace checks passed. No physical passkey workflow, production backend,
publication or deployment was used.

## Gateway grouped sessions proposal

The [light Sessions preview](../services/access-gateway/docs/mockups/sessions.html) and
[dark counterpart](../services/access-gateway/docs/mockups/dark/sessions.html) show one
row per gateway session with app sessions in an extra column. Checkbox chips
allow individual or multiple app-session deletion while retaining the gateway
login. A trash button confirms deletion of the gateway session and all its apps.
Current-browser sessions remain protected. Refresh restores sample data.

Review [light desktop](../services/access-gateway/docs/mockups/sessions-desktop.png),
[dark desktop](../services/access-gateway/docs/mockups/dark/sessions-desktop.png), or
[mobile](../services/access-gateway/docs/mockups/sessions-mobile.png). The
[gateway screen guide](../services/access-gateway/docs/mockups/README.md#grouped-gateway-sessions-proposal)
records the interactions and remaining screenshots. Authored HTMX fragments and
mockup-only JavaScript simulate changes locally. Production implementation is
described below.

Brave/Chromium passed eight layout cases across both themes at 320/390/768/1440
pixels, with keyboard selection, app/gateway deletion, empty apps, confirmation,
Cancel/Escape, focus return, protection, counters, reset and theme navigation.
No page overflow, page/console/CSP errors, HTTP failures, external HTTP requests
or transmitted values occurred. Ten screenshots were visually reviewed; relative
references and whitespace checks passed. No service Go checks, live
authentication, publication or deployment ran for this static mockup.

Gateway production now groups sessions in its existing activity panel, with
real app hostnames, independently selectable app records, gateway trash actions
and native confirmation dialogs. The server validates every app in a selection
against the parent gateway login and caller before one Redis deletion. Existing
ownership/admin rules, current-browser protection and gateway-wide revocation
remain enforced. Errors preserve the table and selected apps; manual panel
refresh preserves other panels' drafts. The session count reflects gateway
logins. See [session management](../services/access-gateway/docs/reference.md#manage-devices-and-sessions).

Implementation checks passed `go build ./...`, `go vet ./...`, `go test ./...`
and `go test -race ./...` in the gateway, with disposable loopback PostgreSQL
and Redis and a writable temporary Go cache. All 434 tests passed, including
integration tests for invalid/foreign/current selections, atomic app batches,
parent survival, cross-replica revocation and preserved device-removal guards.
Parent/component whitespace checks passed.

Brave/Chromium exercised real production handlers with those backends in both
themes at 320/390/768/1440 pixels. All eight cases covered grouping, duplicate
app origins, keyboard selection, app batch deletion, empty apps, gateway
confirmation, rapid Cancel/Escape/reopen, focus restoration, current-browser
protection, scoped refresh, member/long-identity views and sign-out. Injected
deletion failures retained selections and controls; only the expected 503
responses occurred. Requests contained selected hashes and the parent hash;
no unexpected network/page/console/CSP errors or page overflow occurred.
Representative desktop/mobile screenshots were visually reviewed and the
temporary browser harness was removed. All 16 maintained passkey-flow browser
scenarios passed with simulated authenticator/API responses. No physical passkey,
publication or deployment acceptance ran.

## Files and Notes connection terminology

Both services call saved S3 provider settings **connections**, following the
[shared terminology](brand/README.md#files-and-notes-terminology). Page headings,
setup prompts, field labels, help, errors, documentation and HTML previews use
this term. Storage still describes data, providers and physical locations.
Existing routes, form fields, HTMX hooks and database identifiers are preserved.
The primary connection list and first-connection desktop screenshots were
refreshed in both preview themes.

Verification passed `go build ./...`, `go vet ./...`, `go test ./...` and
`go test -race ./...` in Files and Notes, using a writable temporary Go cache
and local HTTP/S3 fixtures. PostgreSQL integration skipped with
`TEST_DATABASE_URL` unset. A temporary Chromium harness passed 208 layout cases:
eight production states across both themes and 320/390/768/1440 pixels, plus
all 36 changed full HTML previews across the same widths. Another 16 production
mobile checks supplied screenshots for visual review. HTML structure and
route/form/HTMX hooks matched the previous versions. Representative desktop and
mobile screenshots were visually inspected; no page exceptions, missing assets
or horizontal overflow occurred in these layout fixtures.

The existing Files navigation regression passed on retry after an intermittent
dialog timing failure; its untouched baseline also passed. Notes' existing
navigation regression failed with `missing #editor`, which reproduced on an
untouched temporary copy of HEAD. No navigation implementation changes were
made. The temporary harnesses were removed. Live SSO/S3, publication and deployment
were not exercised.

## Gateway registration link: one-time login

The [light registration preview](../services/access-gateway/docs/mockups/register.html)
and [dark counterpart](../services/access-gateway/docs/mockups/dark/register.html) add a
PicoCSS split-button group to the recipient's enrollment form. **Create passkey
on this device** remains the default. The attached dropdown offers **Sign in
once**, which removes device naming and shows a separate sign-in action with
an explanation of link consumption and browser access.

The same existing-account link can enroll a passkey or sign in once; using
either consumes it. New-user invitations retain their first-passkey requirement
in this proposal. Success and expired/used-link states are authored HTMX fixtures;
no production authentication behavior changes.

Review the [dropdown screenshot](../services/access-gateway/docs/mockups/register-dropdown-desktop.png)
or [dark mobile screenshot](../services/access-gateway/docs/mockups/dark/register-dropdown-mobile.png).
The [gateway screen guide](../services/access-gateway/docs/mockups/README.md#registration-link-one-time-login-proposal)
records the interactions and scope. Brave/Chromium checked 16 page/theme/viewport
combinations at 320/390/768/1440 pixels, keyboard disclosure/navigation, form
validation, both modes, success/error fixtures and theme links. No page overflow,
browser/CSP errors, HTTP failures, external requests or transmitted draft values
occurred. Twelve screenshots were saved and visually reviewed; whitespace checks
passed. No Go checks, live authentication, publication or deployment ran.

The gateway now implements this flow in its embedded PicoCSS/HTMX UI. Mode
changes swap only the controls, keeping the bearer token in the surrounding
form and sending no draft values in GET requests. One-time login consumes the
same locked PostgreSQL link row as enrollment and creates a Redis session with
the normal lifetime and revocation policy. Failed Redis writes roll back link
consumption; failed commits clean up undisclosed sessions. New-user invitations
retain first-passkey enrollment. Account activity labels link-login sessions
explicitly and preserves legacy unknown-device removal protection.

Implementation verification passed gateway `go build ./...`, `go vet ./...`,
`go test ./...` and `go test -race ./...`, with disposable loopback PostgreSQL
and Redis. Tests cover request guards, replay, expiry, invitation rejection,
competing enrollment/login across replicas, failed/ambiguous Redis writes,
canceled commits, app-session inheritance and revocation. The maintained bridge
runner passed all 16 scenarios. Brave/Chromium exercised real handlers and
backends in both themes at 320/390/768/1440 pixels (16 existing-account/invitation
layouts), keyboard selection, required-name validation, focus after swaps,
retained tokens on simulated network failure, bootstrap and enrollment with
two virtual authenticators, login with WebAuthn unavailable, and used-link
rejection. Screenshots were visually reviewed; no page exceptions occurred.
The temporary browser harness was removed. Physical passkeys, publication and
deployment were not exercised.

## Gateway account identity proposal

The updated [light overview](../services/access-gateway/docs/mockups/index.html) and
[dark overview](../services/access-gateway/docs/mockups/dark/index.html) show the signed-in
username beside Files' shield icon in the upper-right header, with the
**Administrator** badge on the same line. Regular users omit the role badge.
The full-width account strip is
removed; **Sign out** sits below the sidebar navigation and remains visible on
mobile. Devices and enrollment begin on the same row, with consistent panel
spacing and aligned header/workspace frames.

Review the [dark desktop screenshot](../services/access-gateway/docs/mockups/dark/index-desktop.png)
or [dark mobile screenshot](../services/access-gateway/docs/mockups/dark/index-mobile.png).
The [gateway screen guide](../services/access-gateway/docs/mockups/README.md#account-identity-and-alignment-proposal)
links both themes and records verification. Chromium passed 10 layout cases
across both themes and 320/390/768/1440/1920 pixels, plus simulated HTMX actions,
keyboard focus, navigation, theme switching and sign-out destinations. No browser,
CSP or network errors occurred; screenshots were visually reviewed. This is a
record of the mockup checks; production implementation is described below.
The shield/inline-badge follow-up repeated the checks and refreshed screenshots,
also checking unbadged regular-user and long-username header variants in-browser.

Gateway, Files and Notes now implement the
[shared account header](brand/README.md#signed-in-account-header): the same shield,
gateway-linked username and inline administrator-only badge, using identical
local `account-header.css` copies. The frontend and new-app skills and parent
AGENTS.md preserve the pattern for future authenticated services. Files/Notes
resolve the browser destination from the public discovery issuer, with the
documented cloud-home convention in legacy proxy mode. No new runtime setting is
needed. Gateway moves sign-out into its sidebar, removes the old account card,
aligns devices with enrollment and places Refresh in the devices heading.
State fragments update the header through HTMX out-of-band swaps.

Implementation checks passed `go build ./...`, `go vet ./...`, `go test ./...`
and `go test -race ./...` in all three modules. PostgreSQL/Redis integration
tests skipped because TEST_DATABASE_URL/TEST_REDIS_URL were unset; local fixture
and signed-identity tests ran. Regression coverage includes escaped usernames,
signed-role badges, forged legacy-role headers, public account destinations,
expired verification keys and full-page/fragment header ownership.
Chromium checked 130 production-template layouts: both themes at
320/390/768/1440/1920 pixels, all three services with admin/member/long-username
identities, Gateway login/bootstrap/enrollment and Files public shares. Computed
account styles matched across services. Real anchor navigation, keyboard focus,
Gateway sign-out/sign-in, role changes and user-creation retargeting passed with
locally authored responses and production security headers. No page/console/CSP
errors occurred. Desktop/mobile screenshots were inspected visually. The updated
mockups passed another 10 layout cases and their simulated interactions.
The temporary browser harnesses were removed. Skill validation, synchronized
asset/helper comparisons and whitespace checks passed. No live passkey, storage,
publication or deployment acceptance was performed.

## Files rename and move concept

The [light file-actions preview](../services/files/docs/mockups/file-actions.html) and
[dark counterpart](../services/files/docs/mockups/dark/file-actions.html) explore icon
actions with hover/focus tooltips, file renaming, and a native Move dialog with
a collapsible folder hierarchy. The picker offers only the active root and its
descendants, prevents a move into the current folder, and supports inline
subfolder creation under the selected destination. Moving between roots is
unsupported. Conflict fixtures retain drafts; a read-only variant hides writes.

Review the [browser](../services/files/docs/mockups/file-actions-desktop.png),
[move picker](../services/files/docs/mockups/file-move-desktop.png),
[subfolder creation](../services/files/docs/mockups/file-move-create-desktop.png), and
[rename dialog](../services/files/docs/mockups/file-rename-desktop.png).
See the [Files screen guide](../services/files/docs/mockups/README.md#file-actions-rename-and-move)
for interactions and mobile/dark screenshots. The concept continues to use
browser-only sample changes and local HTMX fragments.

Chromium checked both themes, writable/read-only variants and 320/390/768/1440
pixel widths, including rename/move, folder creation, conflicts, invalid and
duplicate names, keyboard tooltips, focus, cancellation and theme navigation.
Screenshots were visually reviewed. Local-reference and whitespace checks passed;
no unexpected requests or browser/CSP errors were observed. No service Go checks,
live storage/auth/Cast acceptance, publication or deployment ran for this concept.

Files now implements the reviewed icon actions and file Rename/Move dialogs,
including lazy root-scoped folder branches and inline subfolder creation. Real
operations use the mapped rclone S3/crypt handle, reject existing destinations,
and lock both physical paths on one PostgreSQL session before rechecking current
access and revisions. Copy completes before source removal; partial completion
is reported. Read-only and public-share write restrictions remain enforced.
The [Files reference](../services/files/docs/reference.md#renaming-and-moving-files)
documents routes, path-bound shares and copy/delete limitations.

Implementation verification passed Files `go build ./...`, `go vet ./...`,
`go test ./...` and `go test -race ./...`, with disposable loopback PostgreSQL
and in-memory S3 fixtures. Chromium exercised real handlers/storage for plain and
encrypted directories in light/dark at 320, 390, 768 and 1440 pixels: 32 writable/
read-only layout cases plus two public-share checks. Rename conflicts, retained
drafts, simulated network-error feedback, lazy trees, duplicate-folder feedback,
folder creation, moves, confirmation dialogs, focus, tooltips and desktop/mobile
input sizing passed. Rendered screenshots were visually reviewed; no unexpected
browser/CSP errors occurred. The maintained audio and Cast browser runners also
passed; Cast used SDK stubs. The temporary acceptance harness was removed before
the complete test/race runs. Parent/component whitespace checks passed. No live
gateway session, production storage, Cast hardware, publication or deployment
was used.

The Share/Cast icon refinement uses a symmetric three-node Share symbol and a
Cast screen with a cutout around its broadcast waves. Production and all Files
mockup copies match, and affected screenshots were refreshed. Chromium covered
24 mockup and 24 production layout cases across light/dark and four widths,
including tooltip checks. Build, vet, full tests and race tests passed; database
integration skipped for this icon-only pass with `TEST_DATABASE_URL` unset.

## Shared S3 connections

The new [Files admin preview](../services/files/docs/mockups/shared-connections-admin.html)
and [Notes admin preview](../services/notes/docs/mockups/shared-connections-admin.html)
explore shared connections alongside the implemented forms. Each has a regular-user
counterpart, a matching dark page and interactive native dialogs. Serve this
checkout over loopback HTTP as described below. Preview links switch roles,
themes and services while preserving the current concept.

Admins get a **Shared** switch only at creation, initially off; edits display
its fixed state. Shared connections reveal a separate **Add user ID as a prefix**
switch. Cards and mapping previews show both path modes. Admins manage shared
connections; users can use them without seeing credentials and continue to
manage their own personal connections. Files and Notes records remain separate.

The implemented path order is bucket, optional gateway UUID, then the user's mapping
prefix. The prefix option is admin-editable only while no user has an attached mapping;
existing S3 objects are not moved. Sharing the connection does not share mapping
settings, although prefix-off mappings to the same location access the same objects.
These pages use static sample fragments and do not change production behavior.

Review screenshots: [Files list](../services/files/docs/mockups/shared-connections-admin-desktop.png),
[Files add](../services/files/docs/mockups/shared-connection-add-desktop.png),
[Notes list](../services/notes/docs/mockups/shared-connections-admin-desktop.png),
[Notes user view](../services/notes/docs/mockups/shared-connections-member-desktop.png),
[Notes dark add](../services/notes/docs/mockups/dark/shared-connection-add-desktop.png).

Verification: Chromium covered 32 combinations across both services, themes and
roles at 320, 390, 768 and 1440 pixels. Each case exercised Add/Edit, the default
and immutable sharing states, conditional prefix controls, both mapping paths,
error-draft retention, blank stored credentials, Cancel/Close/Escape, focus return,
simulated saves and theme round trips. No browser errors, failed responses,
external requests, writes or transmitted draft values were observed. Static
checks covered all 52 pages/fragments, relative links, matching theme fixtures
and matching shared scripts/styles. Desktop/mobile screenshots were captured
and visually inspected. A focused follow-up checks the attached-prefix lock in 16 service/theme/viewport
combinations and refreshes edit screenshots. Git whitespace checks passed in parent, Files and Notes.
The initial mockup pass changed no production code/assets and ran no Go checks
or live S3/auth acceptance. Implementation validation is recorded below. Nothing
was pushed or deployed.

The separate [Razzie Cloud landing page](../services/landing/README.md) introduces
the project at `razzie.cloud` and links to GitHub, Files, and the gateway.
Its [light](../services/landing/previews/desktop-light.png) and
[dark](../services/landing/previews/desktop-dark.png) screenshots show the public
homepage design. Both stacks now include a static landing service: locally at
`http://localhost:8080` and in Swarm at `https://razzie.cloud` after deployment.

Local, interactive concepts for the existing embedded PicoCSS and HTMX frontends.
Each service owns its mockups under `docs/mockups/`. The reviewed layout and
automatic light/dark palettes are now implemented in Files' and the gateway's embedded
templates and stylesheet. The mockups remain separate sample-data design artifacts.
Authentication and storage behavior are unchanged.

The shared direction uses a pale slate canvas, white panels, navy
actions and warm gold navigation accents, small line icons, and consistent spacing. Desktop layouts put navigation
on the left and contextual forms beside the main content. On smaller screens,
navigation wraps and the columns stack.

## Review without running the services

Open the screenshots directly:

- [Files: directory overview](../services/files/docs/mockups/index-desktop.png)
- [Files: nested file browser](../services/files/docs/mockups/browse-desktop.png)
- [Gateway: account management](../services/access-gateway/docs/mockups/index-desktop.png)
- [Gateway: passkey sign-in](../services/access-gateway/docs/mockups/login-desktop.png)
- [Gateway: administrator access denied](../services/access-gateway/docs/mockups/admin-denied-desktop.png)
- [Notes: note library](../services/notes/docs/mockups/index-desktop.png)
- [Notes: Markdown editor](../services/notes/docs/mockups/edit-desktop.png)
- [Files: connections](../services/files/docs/mockups/connections-desktop.png)
- [Files: edit connection dialog](../services/files/docs/mockups/connections-edit-desktop.png)
- [Notes: connections](../services/notes/docs/mockups/storage-desktop.png)
- [Notes: edit connection dialog](../services/notes/docs/mockups/storage-edit-desktop.png)
- [Notes: notebooks](../services/notes/docs/mockups/notebooks-desktop.png)
- [Notes: first notebook](../services/notes/docs/mockups/notebooks-empty-desktop.png)
- [Notes: edit notebook dialog](../services/notes/docs/mockups/notebooks-edit-desktop.png)

Dark versions are also available:

- [Files: directory overview](../services/files/docs/mockups/dark/index-desktop.png)
- [Files: nested file browser](../services/files/docs/mockups/dark/browse-desktop.png)
- [Gateway: account management](../services/access-gateway/docs/mockups/dark/index-desktop.png)
- [Gateway: passkey sign-in](../services/access-gateway/docs/mockups/dark/login-desktop.png)
- [Gateway: administrator access denied](../services/access-gateway/docs/mockups/dark/admin-denied-desktop.png)
- [Notes: note library](../services/notes/docs/mockups/dark/index-desktop.png)
- [Notes: Markdown editor](../services/notes/docs/mockups/dark/edit-desktop.png)

Every mockup screen has a corresponding dark desktop image; the service screen
guides below link the complete sets. The preview bar switches between light and
dark versions of the current screen. Dark presentation is scoped to the mockups.

For clickable previews, run this from the **Razzie Cloud parent checkout**:

```sh
go run scripts/serve.go
```

Then visit:

- [Files](http://127.0.0.1:8765/files/docs/mockups/index.html)
- [Gateway](http://127.0.0.1:8765/access-gateway/docs/mockups/index.html)
- [Gateway sign-in](http://127.0.0.1:8765/access-gateway/docs/mockups/login.html)
- [Gateway admin access denied](http://127.0.0.1:8765/access-gateway/docs/mockups/admin-denied.html)
- [Notes](http://127.0.0.1:8765/notes/docs/mockups/index.html)
- [Files connections](http://127.0.0.1:8765/files/docs/mockups/connections.html)
- [Notes connections](http://127.0.0.1:8765/notes/docs/mockups/storage.html)
- [Notes notebooks](http://127.0.0.1:8765/notes/docs/mockups/notebooks.html)
- [Notes first notebook](http://127.0.0.1:8765/notes/docs/mockups/notebooks-empty.html)

The preview banner links between services. Use HTTP rather than opening HTML as
`file://` so HTMX can fetch the sample fragments. Stop the server with Ctrl+C.

The storage previews have **No connections** links for reviewing inline first-use
forms, plus same-screen theme switches. Existing connections show Add/Edit dialogs
with prefilled public settings and blank credentials. Cancel and Escape return
focus; sample saves close the dialog and show feedback. Error fixtures retain
the draft. Entered values are never sent or persisted. Notes gives notebook
mappings their own **Notebooks** sidebar page: existing cards with Add/Edit dialogs,
or an inline first-notebook form. **Connections** stays on its separate page.
The mockup does not change production settings.

## Files

The directory overview gives each bucket/prefix mapping a compact card. The file
browser uses a stable directory sidebar, a breadcrumb above the title, a readable
table, and a contextual detail/upload column. Sharing has a focused form with
guidance beside it. Connection settings show connection cards and an Add connection
button; Add/Edit fetch forms into a native HTML5 dialog. The first connection
form stays inline when no connections exist. The recipient view has a simpler shell
and only read-only actions.

The original frontend used `aria-label="Breadcrumb"`, while Pico's vendored CSS
expects `aria-label="breadcrumb"`. The implementation uses the lowercase label and a slash divider,
following [Pico's breadcrumb documentation](https://picocss.com/docs/nav#breadcrumb).

See the [Files screen guide](../services/files/docs/mockups/README.md).

## Access Gateway

The account overview separates activity from enrollment and user creation. Devices
are compact rows with disclosure controls for renaming/removal; sessions and user
identifiers retain table layouts. The right column keeps enrollment available
without pushing activity far down the page. The sign-in and registration screens
use a two-column panel with one clear primary action.

The administrator-access denial concept uses a centered branded 403 panel with
cloud-home and account-management exits. Both themes use absolute asset and
navigation URLs so the page can be displayed on a protected app hostname.
Its assets target the documented loopback preview server; the two exit links
target the public cloud and gateway. Chromium checks covered both themes and
four widths on two origins, including a simulated HTTP 403 response, plus keyboard
focus, theme navigation and locally intercepted exit links. See the gateway screen
guide for previews, desktop/mobile screenshots and implementation URL/CSP notes.
The reviewed page is now implemented in the gateway's forward-auth admin denial.
It preserves HTTP 403, live role checks and the existing SSO flow, uses configured
absolute asset/navigation URLs, and applies an error-response-only CSP that
permits gateway styles/images while disabling scripts. Previews remain static
fixtures; the production page follows the browser's color-scheme preference.

Implementation verification passed gateway `go build ./...`, `go vet ./...`,
`go test ./...` and `go test -race ./...`, with newly initialized disposable
loopback PostgreSQL/Redis backends. A temporary browser harness exercised the
real admin check, session storage, renderer and middleware behind a loopback
proxy stand-in. Chromium checked both themes at 320, 390, 768 and 1440 pixels,
including different page/asset hostnames, absolute references, HTTP 403, CSP,
loaded assets, headings, overflow, keyboard focus and locally intercepted exit
links. No page/CSP errors or unexpected failed requests/responses were observed;
desktop/mobile screenshots were visually reviewed. No live deployment, physical
passkeys or production backends were used.

The gateway now shares that layout across browser-facing authorization,
sign-in/callback, API, request-protection, rate-limit, method and static-asset
errors. Status-specific copy uses the same centered logo, badge and exits.
`Accept` preferences select JSON or HTML; unqualified JSON-body requests retain
JSON errors, and gateway HTMX forms keep inline error fragments and drafts.
See [the response contract](../services/access-gateway/docs/reference.md#error-responses).
Build, vet, full tests and race tests passed with disposable loopback
PostgreSQL/Redis. Chromium covered 104 light/dark layout cases, including different
page/asset hostnames, keyboard and absolute-link checks, real HTMX validation,
429 fragment handling with retained drafts, the passkey bridge's explicit JSON
requests, and a real admin denial negotiated as JSON. No browser/CSP errors or
unexpected failed asset loads occurred; representative screenshots were visually
reviewed. Only temporary local fixtures were used for synthetic status variants.

See the [Gateway screen guide](../services/access-gateway/docs/mockups/README.md).

## Notes

Notes has its own submodule and self-contained design mockups.
Screens cover the library, reading, editing, creating a note, tag collections,
tag filtering, first use, and separate connection/notebook settings with
existing/empty states.
Both themes follow the
existing service shell, controls, colors, logo, and spacing. The editor places
Markdown beside a fixed rendered example and keeps attachments below the draft.
Local downloads, sample search, attachment removal/upload fixtures, and save/failure
states make the concept reviewable without backend access. Changes are not saved.

The notebook concept mirrors connection setup: cards and an Add button when
notebooks exist, an inline form for the first notebook, and native Add/Edit dialogs.
Cards show storage location, effective access and encryption. Edit changes only
name and read-only policy; location and encryption are fixed. Add includes the
current rclone crypt controls. Errors retain drafts; successful simulations return
fixed sample cards. The empty notebook fixture has existing connections.

See the [Notes screen guide](../services/notes/docs/mockups/README.md) and
[implemented architecture](../services/notes/docs/architecture.md). The live Go service
uses a separate PicoCSS/HTMX interface with user-managed connections, optional
rclone encryption, notebook selection, explicit conditional saves,
S3 authority, PostgreSQL search and River reconciliation. Compose and Swarm route
it through the gateway; the static mockups remain broader design references.

## Implementation boundaries

These are design artifacts with sample data. Forms fetch static HTML fragments
through the existing vendored HTMX; they never call service APIs. No passkey,
share, upload, account, or connection is created. A small external script
opens/closes native storage dialogs and restores focus. No external assets,
frontend build step, or dependency installation is needed.
The CSP disables inline scripts/styles and HTMX evaluation/history snapshots.

The concepts show layout and interaction patterns rather than exhaustive forms:
bootstrap, advanced crypt compatibility, recovery, failure states, media preview,
and Cast. The production templates retain the existing forms and integration hooks
for those features; this change adds no recovery flow.
Directory descriptions are illustrative copy, not an existing persisted field.
Counters are sample record counts, not storage usage or quota estimates.

## Verification

The separate Notes notebook-page concept passed 88 Chromium layout checks:
22 full pages across both themes and widths of 320, 390, 768 and 1440 pixels.
Notebook empty/populated interactions covered inline first setup, native Add/Edit
dialogs, keyboard focus/return, Cancel/Close/Escape, immutable edit location,
read-only connection policy, optional crypt controls, retained error drafts,
and static saves. Theme/sidebar navigation and connection dialogs also passed.
No entered settings/passwords appeared in requests, and no browser errors or
failed requests were observed. Local links, unique IDs, theme fixture parity
and Git whitespace checks passed. Desktop/mobile screenshots were refreshed and
inspected visually. This revision changes mockups and documentation only; it
does not run Go checks, connect to storage or change the live application.

The storage-dialog concept was checked separately in Chromium: Files and Notes,
both themes, existing/empty connection states, and widths of 320, 390, 768 and
1440 pixels (32 layout cases). Add/Edit, focus containment/return, Escape,
Close/Cancel, public-settings prefill, blank credentials, validation, retained
error drafts, simulated saves and theme round trips passed. Bucket/removal and
notebook fixtures also passed. Requests contained no entered credential values;
no console/page errors or failed responses were observed. Local references,
unique IDs, synchronized dialog assets and Git whitespace checks passed.
List, empty and desktop/mobile edit screenshots were saved for both services
and themes and inspected visually. No production code/assets changed, so Go
checks and live backend acceptance were not run for this concept.

The review used headless Chromium via Playwright against a loopback-only static
server. All 24 full pages (12 per theme) were checked at 1440×1050 and 390×844 for successful loads,
a single primary heading, and page-level horizontal overflow. Representative HTMX
forms and fragment swaps were exercised. Desktop screenshots were captured from
the rendered pages.

The dark pass captured all 12 desktop screens and refreshed the four existing
light screenshots. Theme switching, dark navigation between services, and HTMX
interactions were checked with no browser errors. Sampled visible dark-theme
text/control colors had contrast ratios of at least 6.68:1; this sampling is not
a full accessibility audit. No Go checks were repeated for the dark pass, since
it only changes mockup HTML/CSS, fixture links, documentation, and screenshots.

The initial mockup pass changed only design artifacts. The subsequent branding
pass also updates the embedded header/logo assets and relying-party display names.
See [the branding notes](brand/README.md) for the logo and naming policy.
Hardware passkey/Cast and production backends are not part of the mockup checks.
Nothing was pushed, published, or deployed during these checks.

## Production frontend implementation

Notes now implements the reviewed separate Notebooks page: existing notebook
cards with Add/Edit dialogs, an inline first-notebook form, and connection setup
guidance when no provider exists. Cards include effective access, encryption and
crypt recovery downloads. Real saves refresh the notebook list; safe errors
retain browser drafts. Full-page fallbacks, legacy edit links, immutable location
and crypt settings, revisions and owner scoping are retained. The mockups remain
independent sample-data artifacts.

Files and Notes now use the reviewed connection cards and native HTML5
Add/Edit dialogs. HTMX loads the shared production form and refreshes settings
after saves. Empty storage keeps its first form inline; direct Add/Edit links
retain full-page fallback forms. Error fragments preserve browser drafts without
echoing submitted or saved credentials. Notes keeps its notebook, recovery,
conditional-write and encryption controls, including initialization after swaps.
Attached notebooks lock connection location controls while submitting the saved
values. Both services retain owner scoping, revision checks and existing POST
routes. Local chevrons and HTMX settling without style attributes preserve CSP.

Implementation verification ran `gofmt`, `go build ./...`, `go vet ./...`,
`go test ./... -skip '^TestConnectionBrowserHarness$'` and
`go test -race ./... -skip '^TestConnectionBrowserHarness$'` in both modules.
Only the temporary live-browser harness was excluded from the suites, then removed.
Tests used a newly initialized loopback PostgreSQL database with isolated schemas
and in-memory S3 fixtures. Regression coverage includes inline/list/fallback and
fragment states, escaped metadata, blank credential rendering, owner isolation,
credential retention, revision conflicts, location locks and error retargeting.
Chromium exercised the real handlers for both services in light/dark at 320, 390,
768 and 1440 pixels, covering 32 empty/populated layout cases with real connection
creates, updates and removals. Focus/cleanup, Add/Edit, validation/retry, retained
network-failure drafts, full-page fallback and Notes encryption initialization
after swaps passed. The final pass had no page or CSP errors. Production
screenshots were inspected visually; mockup screenshots remain separate examples.
No production storage, gateway authentication, Cast hardware or deployment was used.

The gateway now uses account-state navigation, a split activity/enrollment layout,
device management disclosures, and distinct login/bootstrap/enrollment panels.
Files uses a navigation shell, directory cards, breadcrumbs, contextual directory
information and upload/new-folder forms, focused settings/sharing forms, and a
separate public share shell. Both follow the browser's color-scheme preference
and keep HTMX/PicoCSS assets local, with CSP-compatible markup.

Validation for the implementation:

- `gofmt` on the new Go regression tests; `go build ./...`, `go vet ./...`, and
  `go test ./...` in both service modules, plus `go test -race ./...` in Files.
- Regression coverage for state transitions, protected activity actions,
  public/read-only UI boundaries, escaping, and navigation in HTMX fragments.
- Rendered production-template fixtures checked in Chromium: 18 page variants,
  two color schemes, and four widths (320, 390, 768, 1440 pixels), totaling 144
  layout checks. Checks included headings, overflow, and role-specific controls.
- Browser interaction checks for device controls, QR display, user creation
  retargeting, sign-out, crypt disclosure, media preview/Escape cleanup, folder
  creation, multipart upload, and validation-error rendering. Mutation responses
  used local template fixtures; the Cast SDK was stubbed.
- Git whitespace checks and comparison of the original/live form routes, field
  names, and upload/media/Cast hooks.

Go checks used a writable temporary build cache. PostgreSQL and Redis integration
variables were unset, so those integration tests skipped. Live database/auth
workflows, hardware WebAuthn, and Cast receiver acceptance were not exercised.
No changes were deployed.

The navigation follow-up aligns service headers with the centered application
frame (and the narrower public-share frame). Selected panels briefly outline
when a valid anchor targets them, including after HTMX loads the target; repeated
activation restarts the cue, and reduced motion uses a timed static outline.
Files has upload/new-folder shortcuts. The earlier default-panel fallback was
removed: bare URLs and unanchored updates do not trigger outlines. The workspace
also fills its grid column, removing the former 1400px inner cap and excess right
gutter while preserving equal horizontal padding.
Browser checks covered 72 light/dark layout cases at 390, 1440, 1920, and 2553
pixels, plus repeated/keyboard/async-fragment navigation, cleanup, reduced motion,
and registration-fragment handling under the existing CSP. Build, vet, and tests
passed for both modules, with Files race checks also passing. Database/Redis
integration variables remained unset; these browser checks used local fixtures.

## Shared connection implementation

Files and Notes now implement personal and administrator-managed shared S3
connections. Admin controls use the gateway's verified signed `admin` claim;
unsigned headers and legacy proxy mode cannot grant administrative authority.
Shared status is immutable in handlers, repositories and SQL. Shared-only UUID
prefixing uses the mapping owner, outside optional crypt, and cannot change while
any user's mappings are attached. Regular users can use shared connections and
continue managing their personal connections. Public Files share credential
resolution and Notes recovery/policy invalidation preserve the right owner scope.

Verification used disposable loopback PostgreSQL and in-memory S3: both modules
passed `go build ./...`, `go vet ./...`, `go test ./...` and their race suites.
Race commands were `go test -race ./... -skip '^TestSharedBrowserHarness$'`.
Only that temporary browser harness was excluded; it ran separately for browser
checks and was then removed. Final `go test ./...` included every maintained
test, followed by `go test -race ./internal/app -run '^TestShared'` to cover
the added shared-prefix/mapping concurrency regression. Tests cover
signed role checks/demotion, forged headers, immutable sharing, cross-user
mapping and recovery isolation, actual plain/crypt physical roots, prefix-off
shared objects, read-only changes and Notes validator invalidation for all owners.

Chromium checked 64 production layouts across both services, themes, roles and
320/390/768/1440-pixel widths. Real Add/Edit, conditional switches after swaps,
blank stored credentials, validation/retry with retained drafts, save focus,
connection creation, mapping creation and effective user paths passed. There
were no unexpected browser/CSP errors or failed responses; rendered screenshots
were inspected visually. Authentication used local signed assertions with real
verification, rather than a live gateway session. No production S3 or deployment
was used. Parent/component whitespace checks passed. Nothing was published or
deployed.

The Sharing block's divider now sits below its controls, separating sharing
from Name and provider settings. Files/Notes production forms and static
previews match. Verification covered 96 rendered production/mockup dialog
cases: both services, light/dark, 320/390/768/1440 pixels, and new/personal/shared
connections. Add/Edit screenshots were refreshed. Both modules passed
`go build ./...`, `go vet ./...`, `go test ./...` and `go test -race ./...`.
Database integration tests skipped because `TEST_DATABASE_URL` was unset for
this styling-only follow-up; loopback fixture tests ran. No live services were
restarted or deployed.

## Connection actions, fixed buckets and addressing defaults

Files and Notes now offer **Use connection** on personal and shared cards. The
selected connection is preselected in mapping setup. **Fixed bucket (optional)**
restricts mappings to one bucket, prefilled and read-only in the browser. Switching
back to an unrestricted connection restores the user's draft bucket. The server
resolves omitted buckets and rejects explicit overrides before S3 access; storage
constructors and locking database triggers enforce the same restriction. Applying
or changing a restriction must remain compatible with every user's existing
mappings. Clearing it preserves saved mapping buckets. New connection forms and
SQL defaults use virtual-hosted addressing; existing path-style choices remain
unchanged and the switch stays available for compatible providers/local fixtures.

The previews include a fixed Cloud storage bucket, unrestricted Team archive,
and personal Use actions. Both themes' connection lists, empty forms and Add/Edit
screenshots were refreshed. Production also loads local Pico icon overrides before
Pico so initial rendering respects the unchanged strict image CSP.

Verification used disposable loopback PostgreSQL and in-memory S3. Both modules
passed build, vet, full tests and race tests. New regression coverage checks
personal/shared creation defaults, fixed-bucket persistence and mapping prefill,
HTTP/repository/storage/SQL override rejection, compatible/incompatible restriction
updates, and updates racing with another user's mapping creation. Notes now
propagates connection-update constraint errors as conflicts, retaining drafts.
Chromium covered 96 production layouts (lists plus fixed and personal mapping
forms) across both services, themes, roles and 320/390/768/1440 widths, including
real creates, retained validation drafts, connection switching and forged submits.
Static previews passed 64 layout cases at those widths, with all Use actions,
optional/fixed forms, empty states and draft retention; entered values never
appeared in requests. Screenshots were inspected visually. Temporary browser
harnesses were removed. No live Docker services, production S3 or deployment was
used.

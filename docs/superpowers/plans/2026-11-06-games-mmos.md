# Juegos y MMOs implementation plan

> Native inline execution, explicitly authorized by the user: prepare the plan and execute directly in this session. Use executing-plans, test-driven-development and verification-before-completion. One independent final review.

**Status:** Implemented and verified; graphical acceptance in GNOME remains pending because the test browser cannot start in this environment. Independent review findings corrected with RED→GREEN regressions; see docs/validation/games-acceptance.md.

**Goal:** Follow the eleven selected games/sagas and discover/watch PC/Android MMOs in two sections, preserving the current reader and personal data.
**Architecture:** Persist follows and article-follow relationships separately from categories. Versioned catalog addition maps existing category/source identities, adds defaults once, and reclassifies locally. Source adapters use bounded public RSS/HTML/structured data; all filtering occurs before pagination.
**Tech Stack:** Current Go, system SQLite, TypeScript, GTK/WebKit; no new runtime/development dependencies.
**Spec:** docs/superpowers/specs/2026-11-06-games-mmos-design.md (approved, including direct execution).

## Global constraints

- Only Juegos and MMOs; Android for mobile. No emulation/community ports, LLMs, login flows or mandatory paid services.
- Existing categories keep rank/preferences. Shared sources fetch once per cycle. Saved snapshots remain independent.
- No fake publication times; distinguish publication, update, day precision and detection.
- Validate actual responses before enabling a site connector. DLS is explicitly partial Android update coverage.
- Work inline in the current clean user repository, as in prior deliveries; all scratch data stays in ignored .superpowers or /tmp. No personal installation from the sandbox.

## Review focus

1. Imported source URLs/category-name collisions preserve user choices; no partial install marker on transaction failure (Task 2 tests).
2. Multi-game stories, disabling one of several shared-source follows, and cursors crossing filters do not hide unrelated follows or duplicate rows (Task 1 tests).
3. Missing/updated-only/day dates and a quiet game do not look newly published on each fetch (Tasks 1/3/4 tests).
4. Official index navigation links, duplicate image/headline links and structural changes are not accepted as articles (Task 3 fixtures).
5. Editing one rule preserves all other rule fields and follow selection survives background refresh; empty follows distinguish missing/disabled/error/quiet sources (Task 5 tests/QA).

### Task 1: Persistent follows, scoped lists and reliable date ordering

**Files:** internal/domain/models.go, following.go; internal/store/migrations/002_following.sql, db.go, follows.go, follows_test.go, categories.go, query.go, articles.go, saved.go.
**Interfaces:** domain.Follow{ID,Name,Scope,Enabled,Platforms,OfficialURL,Coverage,Matchers []FollowMatcher}; FollowMatcher{SourceID,Rule}; Source.FollowScope/Discovery optional; ListQuery.FollowID/MMOView optional. store.PutFollow/ListFollows/DeleteFollow; category role bindings map games/mmos to real category IDs. SQL article_follows and article_discovery relations filter before limit/cursor. Article/ArticleRow expose ModifiedAt and DatePrecision; effective sort uses published, updated, detected in that order.
- [x] Write tests for follow classification, shared sources, disabled profiles, cache updates, saved preservation, filter-aware pagination/cursors, day/update dates.
- [x] Observe failures, then implement additive tables and transaction-safe writes; no schema columns need rewriting.
- [x] Run `go test ./internal/domain ./internal/store` and commit.

### Task 2: Safe feature catalog installation and facade

**Files:** internal/store/feature.go, feature_test.go; internal/catalog/catalog.go; internal/app/service.go, dispatch.go, following.go, following_test.go; catalog/games.json; main.go.
**Interfaces:** domain.FeatureBundle{Version,Categories,Sources,Assignments,Follows}; store.InstallFeature(ctx,bundle) atomically reuses normalized source URLs, maps category IDs and matcher IDs, preserves existing rules/disabled sources, appends category ranks, and records installed version last. catalog.Catalog.Feature optional, main embeds games.json and composes it. Bootstrap includes follows and featureCategories; dispatch CRUD methods use service operations and publish revisions.
- [x] Test collision reuse, rollback, idempotence/user deletion, fresh/existing profiles, invalid follow rules/URLs and save behavior.
- [x] Implement mapped identities and service validation; new follow matchers establish missing category assignments without overwriting existing rules.
- [x] Run `go test ./internal/store ./internal/catalog ./internal/app`; commit implementation. Source activation is finalized in Task 4 only after probes.

### Task 3: Bounded verified official connectors and feed charset

**Files:** internal/sources/feed.go, site.go, document.go, document_test.go, site_test.go; internal/catalog/catalog.go; internal/reader/service.go; testdata/games sanitized small fixtures.
**Interfaces:** SiteRecipe adds explicit mode/article-path policy/limit to existing domain allowlist, preserving old recipes. Shared semantic metadata parser reads JSON-LD/OpenGraph/time and scoped list dates. Index follows only approved article paths, deduplicates, bounds article requests and caches metadata; reports structure changes. Google Play mode extracts developer notes/update date only and retains day precision. Feed XML CharsetReader supports declared encodings through cached x/net/html/charset. Reader reuses safe extracted metadata/body when available.
- [x] Obtain public index/detail responses for Supercell, Riot PC/mobile, Minecraft, Bethesda, FF portal, MDHR and Google Play; inspect structure. Build reduced fixtures preserving observed structures, not invented selectors.
- [x] RED tests: index/nav dedupe, cross-domain redirect rejection, date fields, no script execution, developer-note isolation, unchanged store identity, changed notes, ISO-8859-1.
- [x] Implement smallest per-mode/domain policy required by observed data. Metadata failure preserves excerpt/link and reports source failure when no valid entries exist.
- [x] Run `go test ./internal/sources ./internal/reader`; commit.

### Task 4: Populate and verify the twelve initial follow profiles

**Files:** catalog/games.json, cmd/sourcecheck/main.go if needed, docs/validation/games-sources.json/md.
**Interfaces:** Feature bundle seeds eleven games under Juegos and GW3 under MMOs; MMOs discovery sources use explicit genre rules. Source game-specific identities and broad shared-feed matcher rules avoid LoL/Wild Rift and acronym collisions. Link original pages and mark DLS partial.
- [x] Write representative game/profile selection tests. Configure only feeds/connectors supported by actual probes, using prior research captures plus fresh official pages.
- [x] Replay the actual downloaded responses with production adapters, and verify every declared game has a usable coverage source (quiet source is valid). Record transport constraints and remaining partial coverage truthfully.
- [x] Run catalog/app tests and live/replay source probes; commit.

### Task 5: UI filters, follow editor, dates and empty states

**Files:** frontend/src/api.ts, state.ts, main.ts, styles.css; frontend/index.html; frontend/tests/state.test.cjs, browser-check.cjs.
**Interfaces:** existing list API accepts followId/mmoView; new editor saves complete Follow and all six rule fields, enables/disables/deletes/adds profiles with source selection. Follows selector is category-scoped; MMO view selector supports all/discover/followed. Day/update/detection labels preserve source precision. No client-only filtering of paginated rows.
- [x] Write RED state tests for filter query/reset and complete editor serialization; add future browser regression flow for follow operations.
- [x] Implement within the existing three-pane UI, preserving focus, expanded controls and selection/scroll behavior. Empty follow state shows coverage/source state and official link.
- [x] Run frontend build/typecheck/tests; attempt Browser first, then documented permitted fallback if unavailable. Record graphical blockers honestly; commit.

### Task 6: Acceptance, independent review, documentation and final build

**Files:** internal/app/games_acceptance_test.go; docs/validation/games-acceptance.md; README.md; plan/spec status.
- [x] Test fresh and customized existing profiles, filter pagination, save/restart/offline, disable/shared source and feature migration rollback.
- [x] Run `make check test desktop-build` and binary self-check on a fresh isolated profile. Evaluate a copy of the real profile without writing to it.
- [x] Obtain one independent whole-change review against the approved spec; address Critical/Important findings with RED→GREEN regressions and rerun the full suite. Record deliberate limitations/deferred minors.
- [x] Commit docs/fixes by responsibility, confirm clean Git, deliver executable and exact user installation command. No push or personal installation is part of this task.

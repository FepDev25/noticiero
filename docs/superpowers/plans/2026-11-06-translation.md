# Google Translation Implementation Plan

> Direct inline execution per user's explicit Google/.env instructions. TDD and one final independent review.

**Status:** Implemented, full suite/build and real API probes passed; independent review finding fixed with RED→GREEN regressions. Graphical GNOME check remains pending.

**Goal:** On-demand Spanish news translation with original preserved.
**Architecture:** private config resolver; translation HTTP service + balanced HTML fragments; additive cache and atomic monthly reservation; app facade and guarded reader controls.
**Spec:** docs/superpowers/specs/2026-11-06-translation-design.md
**Constraints:** no secrets in output/Git/client; no cloud mutations or personal install; Google Basic NMT only; translate available content, never fabricate missing article bodies.
**Review focus:** HTML fragments/Unicode, saved vs live hashes, cached offline reads, quota across concurrency/restart, late response selection, .env working directory and GNOME install.

### Task 1: Backend and private setup
- [x] RED config/env and store cache/quota tests; implement .env ignore/resolver, private install, additive004 schema.
- [x] RED translator HTTP/chunking/error/cache/original tests; implement provider/service without new dependencies.
- [x] Run config/store/translator tests; commit.
### Task 2: Facade and reader controls
- [x] RED facade and frontend generation tests; add translate dispatch/bootstrap usage/config, credential ref, original/translated state and settings.
- [x] Build/typecheck/tests and extend browser flow; commit.
### Task 3: Verify and deliver
- [x] Full make check test desktop-build; real tiny API probe with key kept private, isolated self-check.
- [x] One independent whole-change review; fix important findings RED→GREEN and run full suite; docs/clean commits.

# Subsecciones Implementation Plan

> Inline execution authorized by the current action request and the user's established plan-and-direct-execution preference. Use executing-plans, TDD, final independent review and verification-before-completion.

**Goal:** Nest MMOs below Juegos and add three targeted sports subsections.
**Architecture:** Category.ParentID backed by a separate FK relation table; one-time store installation maps existing identities and cached article assignments. Queries remain direct-category; Portada uses root priority. Native Go/SQLite and current TypeScript UI, no dependencies.
**Spec:** docs/superpowers/specs/2026-11-06-subsections-design.md

## Constraints and review focus
- Preserve IDs/preferences/saved content; hierarchy is one level, no cycles.
- Own parent lists, not recursive aggregation; no duplicated global rows.
- Avoid restoring deleted/customized structure on restart.
- Check import URL collisions, source gating, cached article reclassification, stale sports feeds and collapsed-active branches.
- In-place existing repository, no installation or push; public source captures remain in /tmp.

### Task 1: Persistent category hierarchy and priority
- [ ] RED store tests using JSON parentId for pre-feature compilation: persistence, invalid parents/cycles/depth, rename and promotion on delete, Portada rank and direct category pagination.
- [ ] Add Category.ParentID; 003_subsections.sql relation table; store category read/upsert validation in transaction, root rank query. Preserve all existing schema/IDs.
- [ ] Run store/app tests and commit.

### Task 2: Safe default hierarchy and sports coverage
- [ ] RED installer/catalog tests for fresh/old profiles, mapping, deleted parent, rollback/idempotence, team/person selection and snapshots.
- [ ] Add Subsections config to core catalog, store.InstallSubsections after existing feature install. Reuse existing IDs/URLs; bind current MMOs role to Games role. Sports parent comes from existing core category ID/name. Create mapped child categories with independent source assignment rules. Install sources/assignments only once and reclassify caches.
- [ ] Reproduce real downloaded Guardian feeds through production adapter; document technical/date/coverage result.
- [ ] Run targeted tests and commit.

### Task 3: Nested navigation and category editor
- [ ] RED frontend state tests for tree order, expanded branch and active child, breadcrumbs and valid parent choices.
- [ ] Add UI type and nested sidebar with distinct parent/select and disclosure buttons, persistent expansion across refresh. Parent selectors in create/rename forms, contextual category labels in source selectors and reader.
- [ ] Check/build/test frontend, extend graphical fixture, attempt browser test with documented limitations; commit.

### Task 4: Acceptance and delivery
- [ ] Run make check test desktop-build; self-check new and copy of real profile with integrity/preservation assertions.
- [ ] One independent whole-change review; fix Important/Critical with RED→GREEN and full suite. Record limitations and decisions in validation document.
- [ ] Commit docs, clean status and supply installation command.

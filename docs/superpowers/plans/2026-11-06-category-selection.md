# Category selection implementation plan

> Execution: direct implementation in this session, authorized by the user for step 2. Use test-driven-development and verification-before-completion.

**Goal:** Reduce irrelevant articles and technical release noise using explicit, editable local rules.
**Architecture:** Extend domain rules with publisher topics and URL paths, persist feed topics in article JSON, and install catalog assignment defaults once in a transaction. Keep saved snapshots independent.
**Tech stack:** Existing Go/SQLite/TypeScript/GTK host; no new dependencies.
**Spec:** docs/superpowers/specs/2026-11-06-category-selection-design.md

## Steps

1. Domain/parser: write failing tests for positive union, exclusion precedence, exact folded topics, URL path matching independent of query, and RSS/Atom/JSON tags. Implement `Article.Topics`, optional rule fields and `MatchArticle`, preserving `Match` compatibility. Update classification consumer and verify packages.
2. Defaults/storage: test one-time application, preservation of custom rules/deleted categories/saved data and user re-enabling versions. Add transactional `InstallSelectionDefaults`; consume versioned defaults from catalog during Seed. Configure explicit source/category rules and disable the two release sources in initial catalog. Verify catalog/store/app tests.
3. Preferences: expose inclusion/exclusion controls for words, publisher tags and paths using existing forms; preserve all fields when editing. Add descriptions explaining inclusion OR and exclusion precedence. Compile TypeScript and run existing state checks.
4. Real-data evaluation: use an isolated snapshot, refresh captured feed responses through production parser, compare counts and representative accepted/rejected cases. Refine only rules with observed errors; record limitations and evidence.
5. Full `make check test desktop-build`, independent focused code review, fix substantive findings, commit by responsibility and report installation command.

SHELL := /bin/bash
export GOCACHE ?= $(CURDIR)/.superpowers/go-cache
export GOMODCACHE ?= $(CURDIR)/.superpowers/go-mod
export GOFLAGS ?= -buildvcs=false
GO ?= go

.PHONY: check test desktop-build desktop-dev probe-sources test-e2e install-user uninstall-user
frontend/dist/app.js: frontend/src/main.ts frontend/src/state.ts frontend/src/api.ts frontend/src/newspaper-state.ts frontend/src/newspaper.ts frontend/tsconfig.json frontend/build.mjs
	npm --prefix frontend run build

check: frontend/dist/app.js
	test -z "$$($(GO) fmt ./...)"
	$(GO) vet ./...
	npm --prefix frontend run check

test: frontend/dist/app.js
	$(GO) test -race ./internal/... -timeout 60s
	npm --prefix frontend test
	bash packaging/linux/install_test.sh

desktop-build: frontend/dist/app.js
	mkdir -p dist
	$(GO) build -trimpath -o dist/mi-noticiero .

desktop-dev: desktop-build
	./dist/mi-noticiero

probe-sources:
	$(GO) run ./cmd/sourcecheck --input catalog/sources.json --extra catalog/games.json --output docs/validation/sources-with-games.json

test-e2e: frontend/dist/app.js
	node frontend/tests/browser-check.cjs
	node frontend/tests/newspaper-browser.cjs

install-user: desktop-build
	bash packaging/linux/install.sh

uninstall-user:
	bash packaging/linux/uninstall.sh

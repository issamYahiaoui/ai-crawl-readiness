# Open Door: every target CI runs is here.
BIN      := bin/crawl-ready
LDFLAGS  := -s -w
GOFLAGS  := -trimpath

.PHONY: dev build test lint typecheck stats stats-check bench demo site e2e clean

## dev: build, serve the "good" fixture site and audit it
dev: build
	@go run ./tools/fixtureserve -site good -addr 127.0.0.1:8080 & pid=$$!; \
	sleep 1; $(BIN) --allow-private http://127.0.0.1:8080/; code=$$?; kill $$pid; exit $$code

## build: static binary in bin/
build:
	CGO_ENABLED=0 go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/crawl-ready

## site/node_modules: the playground Worker's toolchain (pnpm through corepack)
site/node_modules: site/package.json site/pnpm-lock.yaml
	cd site && pnpm install --frozen-lockfile
	touch $@

test: site/node_modules
	go test -race -count=1 ./...
	cd site && pnpm test

lint: site/node_modules
	golangci-lint run ./...
	cd site && pnpm lint

typecheck: site/node_modules
	go vet ./...
	go build ./...
	GOOS=js GOARCH=wasm go vet ./cmd/playground-wasm
	cd site && pnpm typecheck

## stats: measure size, tests and dependencies, then rewrite the README table
stats:
	go run ./tools/stats

## stats-check: fail if the README table or bench/stats.json is out of date
stats-check:
	go run ./tools/stats -check

## bench: time per site against a local fixture server, written to bench/results.json
bench:
	go run ./tools/bench -out bench/results.json
	go run ./tools/stats

## demo: regenerate the README demo and the walkthrough video (needs vhs, ttyd, ffmpeg)
demo: build
	./demo/record.sh

## e2e: build the site and drive the playground in Chromium
e2e: site site/node_modules
	cd site && pnpm e2e --trace off

## site: assemble the static site Cloudflare serves, in site/dist
site: build
	./site/build.sh

clean:
	rm -rf bin site/dist coverage.out site/test-results site/playwright-report

# Open Door: every target CI runs is here.
BIN      := bin/crawl-ready
LDFLAGS  := -s -w
GOFLAGS  := -trimpath

.PHONY: dev build test lint typecheck stats stats-check bench demo site clean

## dev: build, serve the "good" fixture site and audit it
dev: build
	@go run ./tools/fixtureserve -site good -addr 127.0.0.1:8080 & pid=$$!; \
	sleep 1; $(BIN) --allow-private http://127.0.0.1:8080/; code=$$?; kill $$pid; exit $$code

## build: static binary in bin/
build:
	CGO_ENABLED=0 go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/crawl-ready

test:
	go test -race -count=1 ./...

lint:
	golangci-lint run ./...

typecheck:
	go vet ./...
	go build ./...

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

## site: assemble the static site Cloudflare serves, in site/dist
site: build
	./site/build.sh

clean:
	rm -rf bin site/dist coverage.out

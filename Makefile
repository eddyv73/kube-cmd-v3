# kube-cmd-v3 build targets (plain `go`, no sandbox paths here).
export GO111MODULE := on
export CGO_ENABLED := 0

VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo dev)
PREFIX ?= $(HOME)/.local
LDFLAGS := -s -w -X main.Version=$(VERSION)
TARGETS := darwin/arm64 darwin/amd64 linux/amd64 linux/arm64

.PHONY: build test cover coverhtml vet fmt release install clean

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o kube-cmd-v3 .

test:
	go test -count=1 ./...

# Full gate with per-package coverage report.
cover:
	go test -count=1 -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -5

# HTML coverage report (opens in browser).
coverhtml: cover
	go tool cover -html=coverage.out -o coverage.html

vet:
	go vet ./...

fmt:
	test -z "$$(gofmt -l .)"

# Cross-compile the release binaries into dist/ (used by the release workflow).
release:
	@mkdir -p dist
	@for t in $(TARGETS); do \
		os=$${t%/*}; arch=$${t#*/}; \
		echo "-> dist/kube-cmd-v3-$$os-$$arch"; \
		GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "$(LDFLAGS)" -o dist/kube-cmd-v3-$$os-$$arch . || exit 1; \
	done

install: build
	mkdir -p $(DESTDIR)$(PREFIX)/bin
	install -m 0755 kube-cmd-v3 $(DESTDIR)$(PREFIX)/bin/kube-cmd-v3

clean:
	rm -rf dist kube-cmd-v3 coverage.out coverage.html
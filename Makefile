# kube-cmd-v3 build targets (plain `go`, no sandbox paths here).
.PHONY: build test cover vet fmt clean

build:
	go build -o kube-cmd-v3 .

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

clean:
	rm -f kube-cmd-v3 coverage.out coverage.html

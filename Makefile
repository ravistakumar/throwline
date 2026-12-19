# throwline: build, test and prove the rows. Every Go command runs with a cache under TMPDIR and the
# local toolchain only, so it works inside a sandbox and never downloads a toolchain.

GO        := GOCACHE=$${TMPDIR:-/tmp}/gocache GOTOOLCHAIN=local go
GOOS      := $(shell $(GO) env GOOS)
BIN       := bin/throwline
PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64

.PHONY: build test fmt fmt-check vet lint replay gen gen-check cross check clean

build:
	$(GO) build -trimpath -o $(BIN) ./cmd/throwline

test:
	$(GO) test ./...

fmt:
	gofmt -w .

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "run make fmt; these files are not gofmt-clean:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet ./...

lint: build
	$(BIN) lint

replay: build
	$(BIN) replay --skips replay/skips-$(GOOS).txt

gen: build
	$(BIN) gen --out .

gen-check: build
	$(BIN) gen --out . --check

cross:
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		echo "build dist/throwline-$$os-$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -o dist/throwline-$$os-$$arch ./cmd/throwline || exit 1; \
	done

check: fmt-check vet test build lint replay gen-check

clean:
	rm -rf bin dist

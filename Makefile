# throwline: build, test and prove the rows. Every Go command uses the local toolchain only, so it
# never downloads one. Go's own per-user build cache is used; inside a sandbox that cannot write it,
# set GOCACHE to a folder of your own (never a shared one such as /tmp/gocache).

GO        := GOTOOLCHAIN=local go
GOOS      := $(shell $(GO) env GOOS)
BIN       := bin/throwline
PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64

# On macOS the rows expect the system's own BSD tools and bash 3.2, so replay puts the system
# folders first on PATH, ahead of Homebrew or GNU versions. Other programs are still found later.
ifeq ($(GOOS),darwin)
REPLAY_ENV := PATH=/usr/bin:/bin:/usr/sbin:/sbin:$$PATH
endif

.PHONY: build test fmt fmt-check vet lint replay gen gen-check cross check clean e2e dist links vulncheck demo demo-check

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
	$(REPLAY_ENV) $(BIN) replay --skips replay/skips-$(GOOS).txt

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

# Not part of check. e2e builds and runs the program on real failures; dist takes VERSION from the
# environment or the command line; vulncheck downloads govulncheck, so it needs the network.
GOVULNCHECK_VERSION = v1.10.0

e2e:
	sh scripts/e2e.sh

dist:
	sh scripts/dist.sh

links:
	sh scripts/links.sh

# The demo in examples/demo, in a temporary directory (a few seconds once Go has its build cache).
# demo-check fails when its output differs from examples/demo/transcript.txt; CI runs it.
demo:
	bash examples/demo/run.sh

demo-check:
	sh scripts/demo-check.sh

vulncheck:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

clean:
	rm -rf bin dist

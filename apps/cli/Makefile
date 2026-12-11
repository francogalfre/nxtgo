ROOT := $(shell git rev-parse --show-toplevel)
# The tools module is a separate module, not a workspace member: -modfile is incompatible with go.work.
GO_TOOL := GOWORK=off go tool -modfile=tools/go.mod

# Keep Go build temp files off a small root partition.
export GOTMPDIR ?= $(HOME)/.cache/nxtgo/tmp
$(shell mkdir -p $(GOTMPDIR))

.PHONY: setup build run lint format check-format vet test check-style check

# Build lefthook to a stable path: hooks remember the binary location, and the Go build cache is not stable.
setup:
	GOWORK=off go build -modfile=tools/go.mod -o bin/lefthook github.com/evilmartians/lefthook/v2
	bin/lefthook install

build:
	go build -o bin/nxtgo ./cmd/nxtgo

run:
	go run ./cmd/nxtgo

lint:
	$(GO_TOOL) golangci-lint run

format:
	$(GO_TOOL) golangci-lint fmt

check-format:
	$(GO_TOOL) golangci-lint fmt --diff

vet:
	go vet ./...

test:
	go test -race ./...

check-style:
	@! git -C "$(ROOT)" grep -Il -F -e "$$(printf '\342\200\224')" -- . ':!.agents/skills' ':!.claude/skills' ':!skills-lock.json' ':!apps/cli/tools/go.sum' || (echo "em dash found" && exit 1)
	@git -C "$(ROOT)" ls-files -- '*.go' ':!.agents' ':!.claude' | (cd "$(ROOT)" && xargs wc -l) | awk '$$1 > 300 && $$2 != "total" { print $$2 " has " $$1 " lines (max 300)"; bad=1 } END { exit bad }'

check: check-format vet lint test check-style

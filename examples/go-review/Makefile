GO ?= go
DOCKER ?= docker
IMAGE ?= go-review
TAG ?= dev
ARCH ?= $(shell $(GO) env GOARCH)
PORT ?= 8080

export GOWORK := off
export GOTOOLCHAIN := local
export GOPROXY := off

.PHONY: build test vet race check linux image run docker-run

build:
	$(GO) build -trimpath -buildvcs=false -o bin/ ./cmd/review

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

race:
	$(GO) test -race ./...

check: vet test build

linux: export GOOS := linux
linux: export GOARCH := $(ARCH)
linux: export CGO_ENABLED := 0
linux:
	$(GO) build -trimpath -buildvcs=false -o bin/linux-$(ARCH)/review ./cmd/review

image:
	$(DOCKER) build --network=none --platform linux/$(ARCH) -t "$(IMAGE):$(TAG)" .

run:
	$(GO) run ./cmd/review

docker-run:
	$(DOCKER) run --rm --read-only -p "127.0.0.1:$(PORT):8080" "$(IMAGE):$(TAG)"

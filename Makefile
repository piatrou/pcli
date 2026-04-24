VERSION ?= dev
LDFLAGS = -ldflags "-X github.com/piatrou/pcli/internal/version.Version=$(VERSION)"

.PHONY: build test lint install

build:
	go build $(LDFLAGS) -o bin/pcli ./cmd/pcli

test:
	go test ./...

lint:
	go vet ./...

install:
	go install $(LDFLAGS) ./cmd/pcli

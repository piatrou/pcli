VERSION ?= dev
LDFLAGS = -ldflags "-X github.com/piatrou/pcli/internal/version.Version=$(VERSION)"

.PHONY: build test lint install clean release

build:
	go build $(LDFLAGS) -o bin/pcli ./cmd/pcli

test:
	go test ./...

test-e2e:
	go test ./test/e2e/... -timeout 120s

lint:
	go vet ./...

install:
	go install $(LDFLAGS) ./cmd/pcli

clean:
	rm -rf bin/ dist/

release:
	goreleaser release --clean

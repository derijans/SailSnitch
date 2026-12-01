BINARY := sailsnitch-agent
TARGET_ARCH := arm64

GO_LDFLAGS ?=

export CGO_ENABLED := 0

all: lint test build

build:
	GOOS=linux GOARCH=$(TARGET_ARCH) go build -trimpath -buildmode=pie -ldflags "$(GO_LDFLAGS)" -o $(BINARY) .

test:
	go test ./...

race:
	CGO_ENABLED=1 go test -race ./...

lint:
	test -z "$$(gofmt -l .)"
	go vet ./...
	staticcheck ./...

clean:
	rm -f $(BINARY)

.PHONY: all build test race lint clean

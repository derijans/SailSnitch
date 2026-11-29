BINARY := sailsnitch-agent
TARGET_ARCH := arm64

export CGO_ENABLED := 0

all: lint test build

build:
	GOOS=linux GOARCH=$(TARGET_ARCH) go build -trimpath -o $(BINARY) .

test:
	go test ./...

lint:
	test -z "$$(gofmt -l .)"
	go vet ./...
	staticcheck ./...

clean:
	rm -f $(BINARY)

.PHONY: all build test lint clean

VERSION := $(shell git describe --tags)

.PHONY: build test generate clean

build:
	go build -o _bin/sqlla -ldflags="-X main.Version=$(VERSION)" ./cmd/sqlla

test: generate
	go test -v -race ./...
	cd _example && go test -v -race ./...
	go vet ./...
	cd _example && go vet ./...

generate:
	cd _example && go generate ./...

clean:
	rm -rf _bin

GO_VERSION = $(shell go version)
OS_ARCH = $(word 4, $(GO_VERSION))
OS = $(word 1,$(subst /, ,$(OS_ARCH)))
ARCH = $(word 2,$(subst /, ,$(OS_ARCH)))
BIN_NAME=jrpc_server

ifeq (${OS}, windows)
	BIN_NAME=$(BIN_NAME).exe
endif

.PHONY: build check-go-version test coverage

check-go-version:
ifeq ($(GO_VERSION) | $(grep -E 'go1\.2[0-9]'),) # empty result from egrep
	$(error wrong go version: $(GO_VERSION))
else
	@echo "Found Go version: $(GO_VERSION)"
endif

test: check-go-version
	go -C file_parser test -v -covermode=atomic -coverprofile=coverage.out ./...

lint: check-go-version
	@cd file_parser && \
		golangci-lint -c ../.golangci.yaml run --new-from-rev HEAD ./... && \
		cd ..

coverage: check-go-version
	go -C file_parser tool cover -func=coverage.out

build: check-go-version
	@echo "The server is compiling..."
	@GOOS=$(OS) GOARCH=$(ARCH) go -C file_parser build -o ../bin/$(BIN_NAME) ./cmd
	@echo "Success!"

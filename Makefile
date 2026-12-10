GO_VERSION = $(shell go env GOVERSION)

.PHONY: build check-go-version test coverage

check-go-version:
ifeq ($(shell go env GOVERSION | grep -E 'go1\.2[0-9]'),) # empty result from egrep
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
	@echo "Compiling Go Parser..."
	@mkdir -p ./bin
	@go -C file_parser build -o ../bin/jrpc_server ./cmd

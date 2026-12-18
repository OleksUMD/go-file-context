GO_VERSION := $(shell go version)
VIM_VERSION := $(shell vim --version | head -n1)
OS_ARCH = $(word 4, $(GO_VERSION))
OS = $(word 1,$(subst /, ,$(OS_ARCH)))
ARCH = $(word 2,$(subst /, ,$(OS_ARCH)))
BIN_NAME=jrpc_server

ifeq (${OS}, windows)
	BIN_NAME=$(BIN_NAME).exe
endif

.PHONY: build check-go-version test coverage

check-go-version:
ifeq ($(shell echo '$(GO_VERSION)' | grep -E 'go1\.2[0-9]'),) # empty result from grep
	$(error wrong go version: $(GO_VERSION))
else
	@echo "\nFound Go version: $(GO_VERSION)"
endif

check-vim-version:
ifeq ($(shell echo '$(VIM_VERSION)' | grep -E '^VIM.*9\.[2]'),) # empty result from grep
	$(error wrong Vim version: $(VIM_VERSION))
else
	@echo "\nFound Vim version: $(VIM_VERSION)"
endif

test-server: check-go-version
	@echo "Testing Go Server...\n"
	go -C server/gateway test -v -covermode=atomic -coverprofile=coverage.out ./...

test-client: check-vim-version
	@echo "Testing the Vim client...\n"
	vim -u NONE -i NONE -N -X -es -S tests/run_tests.vim

test: test-server test-client

lint: check-go-version
	@cd server/gateway && \
		golangci-lint -c ../../.golangci.yaml run --new-from-rev HEAD ./... && \
		cd ../..

coverage: test-server
	go -C server/gateway tool cover -func=coverage.out

build: check-go-version
	@echo "The server is compiling..."
	@GOOS=$(OS) GOARCH=$(ARCH) go -C server/gateway build -o ../../bin/$(BIN_NAME) ./cmd
	@echo "Success!"

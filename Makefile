BIN_DIR := bin
PREFIX ?= $(HOME)/.local
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

LDFLAGS := -s -w
ifneq ($(VERSION),)
LDFLAGS += -X main.version=$(VERSION)
endif

BUILD_FLAGS := -trimpath -ldflags="$(LDFLAGS)"

CROSS_BINS := kikite-ctl kikite-obs
LINUX_BINS := kikite-waybar kikite-polybar
DARWIN_BINS := kikite-sketchybar

BINARIES := $(CROSS_BINS)
EXE :=
ifeq ($(GOOS),linux)
BINARIES += $(LINUX_BINS)
else ifeq ($(GOOS),darwin)
BINARIES += $(DARWIN_BINS)
else ifeq ($(GOOS),windows)
EXE := .exe
endif

.PHONY: build build-all test install clean

build:
	@mkdir -p "$(BIN_DIR)"
	@set -e; for bin in $(BINARIES); do \
		echo "Building $$bin$(EXE)..."; \
		GOOS=$(GOOS) GOARCH=$(GOARCH) go build $(BUILD_FLAGS) -o "$(BIN_DIR)/$$bin$(EXE)" "./cmd/$$bin"; \
	done

build-all:
	@mkdir -p "$(BIN_DIR)"
	go build $(BUILD_FLAGS) -o "$(BIN_DIR)/" ./cmd/...

test:
	go vet ./... && go test -race ./...

install: build
	@mkdir -p "$(PREFIX)/bin"
	@set -e; for bin in $(BINARIES); do \
		echo "Installing $$bin$(EXE) to $(PREFIX)/bin..."; \
		install -m 755 "$(BIN_DIR)/$$bin$(EXE)" "$(PREFIX)/bin/$$bin$(EXE)"; \
	done

clean:
	rm -rf "$(BIN_DIR)"

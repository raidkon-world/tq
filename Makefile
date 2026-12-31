PREFIX ?= .deps/install
JQ_SRC := .deps/jq-1.8.1
JQ_TAR := third_party/jq-1.8.1.tar.gz
JOBS ?= $(shell nproc 2>/dev/null || sysctl -n hw.ncpu 2>/dev/null || echo 2)
GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

export CGO_ENABLED := 1
export CGO_CFLAGS := -I$(abspath $(PREFIX))/include
export CGO_LDFLAGS := $(abspath $(PREFIX))/lib/libjq.a $(abspath $(PREFIX))/lib/libonig.a -lm $(if $(filter windows,$(GOOS)),-lshlwapi -pthread,)

.PHONY: all libjq build test cover dist clean

all: build

libjq: $(PREFIX)/lib/libjq.a

$(PREFIX)/lib/libjq.a: $(JQ_TAR)
	mkdir -p .deps
	rm -rf $(JQ_SRC)
	tar -xzf $(JQ_TAR) -C .deps
	cd $(JQ_SRC) && ./configure --prefix="$(abspath $(PREFIX))" --disable-maintainer-mode --with-oniguruma=builtin
	$(MAKE) -C $(JQ_SRC) -j$(JOBS)
	$(MAKE) -C $(JQ_SRC) install

build: libjq
	mkdir -p bin
	go build -trimpath -o bin/tq$(if $(filter windows,$(GOOS)),.exe,) ./cmd/tq

test: libjq
	go test ./...

cover: libjq
	go test ./... -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out
	@go tool cover -func=coverage.out | awk '/^total:/ {print}'
	@pct=$$(go tool cover -func=coverage.out | awk '/^total:/ {gsub("%","",$$3); print $$3}'); \
	awk -v p="$$pct" 'BEGIN { if (p+0 < 100) { printf "coverage %.1f%% < 100%%\n", p; exit 1 } }'

dist: libjq
	mkdir -p dist
	go build -trimpath -ldflags="-s -w" -o dist/tq ./cmd/tq

clean:
	rm -rf .deps bin dist coverage.out coverage.html

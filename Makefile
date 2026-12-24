BINARY := gtarot
PREFIX ?= $(HOME)/.local
BINDIR := $(PREFIX)/bin

.PHONY: build install uninstall test clean web serve test-web

build:
	go build -o $(BINARY) .

install: build
	install -d $(BINDIR)
	install -m 0755 $(BINARY) $(BINDIR)/$(BINARY)

uninstall:
	rm -f $(BINDIR)/$(BINARY)

test:
	go test ./...

clean:
	rm -f $(BINARY)
	rm -rf dist

# dist/ is the whole web version: plain files for any static host
web:
	mkdir -p dist
	cp web/*.html web/*.css web/*.svg web/app.js web/simple.js web/reading.js dist/
	go run -tags webdata . > dist/data.js
	cat "$$(go env GOROOT)"/*/wasm/wasm_exec.js > dist/go.js
	GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o dist/scene.wasm ./cmd/web

serve: web
	cd dist && python3 -m http.server 8000

# the browser half of the save tests; needs Node
test-web: web
	node --test web/reading.test.js

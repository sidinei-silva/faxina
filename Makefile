TAGS := webkit2_41
VERSION ?= $(or $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^v//'),dev)

.PHONY: dev build dist package-deb package-arch test vet check scan dry-run

frontend/dist/index.html:
	cd frontend && npm ci --silent && npm run build --silent

dev:
	wails dev -tags $(TAGS)

build:
	wails build -tags $(TAGS) -trimpath

test: frontend/dist/index.html
	go test -tags $(TAGS) ./...

vet: frontend/dist/index.html
	go vet -tags $(TAGS) ./...

check: vet test
	cd frontend && npm run check --silent

scan: frontend/dist/index.html ## varredura sem UI (somente leitura)
	go run -tags $(TAGS) . --scan-json

dry-run: frontend/dist/index.html ## prévia do Clean padrão sem executar nada
	go run -tags $(TAGS) . --clean-dry-run

# Binário de distribuição sem o CLI do Wails: só Go e npm. Usado pelo PKGBUILD e pelo .deb.
dist:
	cd frontend && npm ci --silent && npm run build --silent
	go build -tags desktop,production,$(TAGS) -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o build/bin/faxina .

# .deb gerado num Ubuntu 22.04 descartável: a glibc mais antiga faz o pacote servir no 22.04 e no 24.04.
package-deb:
	mkdir -p dist
	docker run --rm --label faxina-test -v "$(CURDIR)":/src:ro -v "$(CURDIR)/dist":/out \
		-v "$$(dirname $$(dirname $$(mise which go)))":/opt/go:ro -v "$$(realpath $$(dirname $$(dirname $$(mise which node))))":/opt/node:ro \
		-e PATH=/opt/go/bin:/opt/node/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
		-e VERSION=$(VERSION) ubuntu:22.04 bash /src/packaging/deb/docker-build.sh

package-arch:
	cd packaging/arch && makepkg -f

VERSION ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)

.PHONY: run web web-dev test build sync docker compose clean

run:
	go run .

web:
	cd web && npm ci --no-audit --no-fund && npm run build

web-dev:
	cd web && npm run dev

test:
	go test ./...

build: web
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.buildVersion=$(VERSION)" -o bin/deadlock-coach .

sync:
	python3 scripts/sync-game-data.py

docker:
	docker build --build-arg VERSION=$(VERSION) -t deadlock-coach:$(VERSION) .

compose:
	docker compose up --build

clean:
	rm -rf bin

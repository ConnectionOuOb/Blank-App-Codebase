.PHONY: compute-build api-build web-install web-build test smoke

export PATH := $(HOME)/.local/node-v22.14.0/bin:$(HOME)/.cargo/bin:$(PATH)

compute-build:
	cd compute && cargo build --locked --release

api-build:
	cd backend && go build -o bin/api ./cmd/api

web-install:
	cd web && npm ci

web-build:
	cd web && npm run typecheck && npm run build

test:
	cd compute && cargo test --locked
	cd backend && go test -race ./...

smoke:
	./scripts/smoke.sh

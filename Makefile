.PHONY: dev backend-dev frontend-dev build test lint docker-build docker-run

dev:
	docker compose up --build
backend-dev:
	go run ./cmd/server
frontend-dev:
	cd web && npm run dev
build:
	cd web && npm ci && npm run build && cd .. && rm -rf internal/server/static && mkdir -p internal/server/static && cp -R web/dist/* internal/server/static/ && go build ./cmd/server
test:
	go test ./... && cd web && npm test -- --run
lint:
	go test ./... && cd web && npm run lint
docker-build:
	docker build -t brain-sucker-web .
docker-run:
	docker run --env-file .env -p 8080:8080 brain-sucker-web

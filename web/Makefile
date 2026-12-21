.PHONY: build dev-api dev-web test

# Satu binary berisi API dan portal: web/bin/exambro-server
build:
	cd frontend && npm ci && npm run build
	find backend/internal/webui/dist -mindepth 1 ! -name .gitkeep -delete
	cp -R frontend/build/. backend/internal/webui/dist/
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../bin/exambro-server ./cmd/server

dev-api:
	cd backend && go run ./cmd/server

dev-web:
	cd frontend && npm run dev

# Memakai database terpisah karena isinya dikosongkan di setiap tes.
TEST_DATABASE_URL ?= postgres://postgres@127.0.0.1:5432/exambro_test?sslmode=disable
test:
	cd backend && go vet ./... && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test ./...
	cd frontend && npm run check

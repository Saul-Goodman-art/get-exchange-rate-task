.PHONY: build test docker-build run lint proto migrate docker-up docker-down coverage clean help

# ─── Variables ───────────────────────────────────────────────
APP_NAME      := app
BIN_DIR       := bin
BINARY_PATH   := $(BIN_DIR)/$(APP_NAME)
DOCKER_IMAGE  := usdt-rate-app

# Structure
MIGRATION_DIR := ./migrations
BUILD_DIR     := ./build
DEPLOY_DIR    := ./deployments
CONFIGS_DIR   := ./configs

# DSN for local migrations
DB_DSN        := "postgres://postgres:postgres@localhost:5432/usdt_rates?sslmode=disable"

# ─── Build ───────────────────────────────────────────────────

# Build execution file for Windows
build-windows:
	@echo "🔨 Building application for Windows..."
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
	go build -o $(BIN_DIR)/$(APP_NAME).exe ./cmd/app

# Build execution file for Linux
build-linux:
	@echo "🔨 Building static Linux binary..."
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build -ldflags="-w -s" -o $(BINARY_PATH) ./cmd/app

# ─── Run ─────────────────────────────────────────────────────
run: build
	@echo "🚀 Starting application locally..."
	./$(BINARY_PATH)

# ─── Testing ─────────────────────────────────────────────────
# ⚠️ Running Docker is required! (for testcontainers)
test:
	@echo "🧪 Running unit & integration tests..."
	go test ./... -v -race -count=1


# ─── Docker ──────────────────────────────────────────────────
docker-up:
	@echo "🐳 Starting full stack..."
	docker compose -f $(DEPLOY_DIR)/docker-compose.yml up -d --build

docker-down:
	@echo "🛑 Stopping stack and removing volumes..."
	docker compose -f $(DEPLOY_DIR)/docker-compose.yml down -v

# ─── Linting ─────────────────────────────────────────────────
lint:
	@echo "🔍 Running golangci-lint..."
	golangci-lint run ./...

# ─── Protobuf ────────────────────────────────────────────────
# Regeneration .pb.go files from .proto
proto:
	@echo "📦 Generating protobuf code..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/rates.proto

# ─── Cleanup ─────────────────────────────────────────────────
clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf $(BIN_DIR)

